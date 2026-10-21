// Package search provides a high-performance fuzzy search engine for Appman catalog entries.
package search

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"
	"syscall"
	"time"

	"appman/appimage"
	"appman/config"
	"appman/exceptions"
	"appman/search/engine"
	"appman/tui"
	"appman/types"

	"golang.org/x/term"
)

// NewSearchEngine creates a new search engine with the given options.
func NewSearchEngine(mirror string, opts EngineOptions) (*Engine, error) {
	cachePath := opts.CachePath
	if cachePath == "" && opts.CacheMode == engine.CacheModeFile {
		cfgPath, err := config.GetPath()
		if err != nil {
			return nil, fmt.Errorf("config path: %w", err)
		}
		cacheDir := filepath.Dir(cfgPath)
		cachePath = filepath.Join(cacheDir, "search-index.msgpack")
	}

	// Compute index version from mirror URL for cache invalidation
	indexVersion := computeIndexVersion(mirror)

	engineOpts := engine.EngineOptions{
		ScoringWeights: opts.ScoringWeights,
		CacheMode:      opts.CacheMode,
		CachePath:      cachePath,
		IndexVersion:   indexVersion,
		MaxCandidates:  opts.MaxCandidates,
		EnableFuzzy:    opts.EnableFuzzy,
	}

	eng := engine.NewSearchEngine(engineOpts)

	e := &Engine{
		mirror:       mirror,
		engine:       eng,
		cachePath:    cachePath,
		indexVersion: indexVersion,
	}

	return e, nil
}

// Engine is the main search engine interface.
type Engine struct {
	mirror       string
	engine       *engine.SearchEngine
	cachePath    string
	indexVersion string
}

// EngineOptions configures the search engine.
type EngineOptions struct {
	CacheMode      engine.CacheMode
	CachePath      string
	MaxCandidates  int
	EnableFuzzy    bool
	ScoringWeights *engine.ScoringWeights
}

// DefaultEngineOptions returns default engine options.
func DefaultEngineOptions() EngineOptions {
	return EngineOptions{
		CacheMode:      engine.CacheModeFile,
		MaxCandidates:  1000,
		EnableFuzzy:    false, // strict text match — list shrinks to real hits
		ScoringWeights: nil, // use defaults
	}
}

// Search performs a search with the given options.
func (e *Engine) Search(opts engine.SearchOptions) (engine.SearchResult, error) {
	return e.engine.Search(opts)
}

// SearchStreaming performs a streaming search.
// The caller should call the Cancel function to terminate the search early.
func (e *Engine) SearchStreaming(opts engine.SearchOptions) engine.StreamingResult {
	return e.engine.SearchStreaming(opts)
}

// BuildIndex builds the search index from the catalog.
func (e *Engine) BuildIndex(apps []types.AppmanIndex) error {
	return e.engine.BuildIndex(apps)
}

// GetEntry returns an entry by index.
func (e *Engine) GetEntry(idx int) *types.AppmanIndex {
	return e.engine.GetEntry(idx)
}

// GetEntryByID returns an entry by ID.
func (e *Engine) GetEntryByID(id string) *types.AppmanIndex {
	return e.engine.GetEntryByID(id)
}

// GetAllEntries returns all entries.
func (e *Engine) GetAllEntries() []types.AppmanIndex {
	return e.engine.GetAllEntries()
}

// FormatPreview builds a preview string for an entry.
func (e *Engine) FormatPreview(entryIdx, width, height int) string {
	return e.engine.FormatPreview(entryIdx, width, height)
}

// FetchCatalog fetches the catalog from the mirror.
func FetchCatalog(mirror string) ([]types.AppmanIndex, error) {
	targetURL := fmt.Sprintf("%s/%s", strings.TrimRight(mirror, "/"), "index.min.json")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := (&http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConnsPerHost: 100,
		},
	}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch catalog index: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read catalog response: %w", err)
	}

	var apps []types.AppmanIndex
	if err := json.Unmarshal(body, &apps); err != nil {
		return nil, fmt.Errorf("parse catalog index: %w", err)
	}
	return apps, nil
}

// RunInteractiveSearch runs the interactive fuzzy finder using the custom engine.
func RunInteractiveSearch(eng *Engine, apps []types.AppmanIndex) error {
	return RunInteractiveSearchFiltered(eng, apps, "")
}

// RunInteractiveSearchFiltered runs the interactive finder with an optional category filter.
func RunInteractiveSearchFiltered(eng *Engine, apps []types.AppmanIndex, filter string) error {
	if err := eng.BuildIndex(apps); err != nil {
		return err
	}
	return runFuzzyFinder(eng, apps, filter)
}

// runFuzzyFinder implements a custom interactive fuzzy finder using the engine.
//
// Important: search is re-run ONLY when the query changes — never on ↑/↓ navigation.
// That prevents the result list from "jumping" while the user moves the cursor.
// Details are shown only in the right-hand panel (no separate details page).
func runFuzzyFinder(eng *Engine, apps []types.AppmanIndex, categoryFilter string) error {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return errors.New("not a terminal")
	}

	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("failed to set raw mode: %w", err)
	}
	defer term.Restore(fd, oldState)

	const nl = "\r\n"
	clear := "\033[H\033[2J"
	hideCursor := "\033[?25l"
	showCursor := "\033[?25h"

	fmt.Print(hideCursor)
	defer fmt.Print(showCursor)

	query := ""
	selectedIdx := 0 // index into results
	scrollOff := 0   // first visible row in results
	results := []engine.ScoredEntry{}
	totalHits := 0    // matches for current query (before display limit)
	catalogTotal := 0 // full catalog size
	var uiMu sync.Mutex
	installedSet := getInstalledExecutables()

	const searchLimit = 500 // fetch more than one screen; slice for display

	termSize := func() (w, h int) {
		w, h, _ = term.GetSize(fd)
		if w < 48 {
			w = 48
		}
		if h < 12 {
			h = 12
		}
		return w, h
	}

	layout := func(width, height int) (listW, prevW, listHeight int) {
		// header 3 + footer 2
		listHeight = height - 5
		if listHeight < 4 {
			listHeight = 4
		}
		if width >= 72 {
			listW = width * 50 / 100
			if listW < 30 {
				listW = 30
			}
			if listW > width-28 {
				listW = width - 28
			}
			prevW = width - listW - 1
		} else {
			listW = width
			prevW = 0
		}
		return listW, prevW, listHeight
	}

	fit := func(s string, max int) string {
		return tui.Truncate(s, max)
	}

	// refreshSearch runs the engine. Call ONLY when query/filter changes.
	refreshSearch := func() {
		opts := engine.SearchOptions{
			Query:     query,
			Limit:     searchLimit,
			Filter:    categoryFilter,
			Fields:    []string{"name", "id", "summary", "category", "maintainer"},
			Diversify: false, // stable order while typing / navigating
		}
		result, err := eng.Search(opts)
		if err != nil {
			results = nil
			totalHits = 0
		} else {
			results = result.Entries
			totalHits = result.TotalHits
			if result.CatalogTotal > 0 {
				catalogTotal = result.CatalogTotal
			}
		}
		// Reset cursor when the result set changes
		selectedIdx = 0
		scrollOff = 0
	}

	// ensureVisible adjusts scroll so selectedIdx is on screen.
	ensureVisible := func(listHeight int) {
		if selectedIdx < scrollOff {
			scrollOff = selectedIdx
		}
		if selectedIdx >= scrollOff+listHeight {
			scrollOff = selectedIdx - listHeight + 1
		}
		if scrollOff < 0 {
			scrollOff = 0
		}
	}

	listRow := func(absIdx int, entry engine.ScoredEntry, listW int) string {
		name := entry.Entry.Name
		installed := isAppInstalled(*entry.Entry, installedSet)
		if installed {
			name = name + " ✓"
		}
		cat := "—"
		if len(entry.Entry.Categories) > 0 {
			cat = entry.Entry.Categories[0]
		}

		inner := listW - 2
		catW := 12
		if catW > inner/3 {
			catW = inner / 3
		}
		if catW < 6 {
			catW = 6
		}
		nameW := inner - catW - 1
		if nameW < 10 {
			nameW = inner
			catW = 0
		}

		namePart := fit(name, nameW)
		catPart := ""
		if catW > 0 {
			catPart = fit(cat, catW)
		}

		var row string
		if absIdx == selectedIdx {
			row = tui.Green("►") + " "
			if installed {
				row += tui.Green(tui.PadRight(namePart, nameW))
			} else {
				row += tui.Yellow(tui.PadRight(namePart, nameW))
			}
			if catW > 0 {
				row += " " + tui.Blue(tui.PadRight(catPart, catW))
			}
		} else {
			row = "  "
			if installed {
				row += tui.Green(tui.PadRight(namePart, nameW))
			} else {
				row += tui.PadRight(namePart, nameW)
			}
			if catW > 0 {
				row += " " + tui.PadRight(catPart, catW)
			}
		}
		return tui.PadRight(row, listW)
	}

	previewRows := func(prevW, listHeight int) []string {
		if prevW <= 0 || selectedIdx < 0 || selectedIdx >= len(results) {
			return nil
		}
		app := *results[selectedIdx].Entry
		raw := formatPreviewPanel(app, prevW-1, installedSet)
		lines := strings.Split(raw, "\n")
		if len(lines) > listHeight {
			lines = lines[:listHeight]
		}
		return lines
	}

	// render draws current state — does NOT re-query the engine.
	render := func() {
		uiMu.Lock()
		defer uiMu.Unlock()

		width, height := termSize()
		listW, prevW, listHeight := layout(width, height)
		ensureVisible(listHeight)

		var b strings.Builder
		b.WriteString(clear)

		// Header
		b.WriteString(tui.Blue("◆"))
		b.WriteString(" ")
		b.WriteString(tui.Yellow("Search"))
		if categoryFilter != "" {
			label := strings.TrimPrefix(categoryFilter, "category:")
			b.WriteString("  ")
			b.WriteString(tui.Blue("·"))
			b.WriteString(" ")
			b.WriteString(tui.Green(label))
		}
		b.WriteString(nl)
		b.WriteString("  ")
		b.WriteString(tui.Blue("Query"))
		b.WriteString("  ")
		b.WriteString(query)
		b.WriteString(tui.Yellow("█"))
		b.WriteString(nl)
		b.WriteString(tui.Blue(strings.Repeat("─", width)))
		b.WriteString(nl)

		// Body
		pLines := previewRows(prevW, listHeight)
		for row := 0; row < listHeight; row++ {
			abs := scrollOff + row
			var left string
			if len(results) == 0 && row == 0 {
				left = tui.PadRight("  "+tui.Yellow("No matches"), listW)
			} else if abs < len(results) {
				left = listRow(abs, results[abs], listW)
			} else {
				left = strings.Repeat(" ", listW)
			}
			b.WriteString(left)
			if prevW > 0 {
				b.WriteString(tui.Blue("│"))
				right := ""
				if row < len(pLines) {
					right = pLines[row]
				}
				b.WriteString(tui.PadRight(right, prevW))
			}
			b.WriteString(nl)
		}

		// Footer
		b.WriteString(tui.Blue(strings.Repeat("─", width)))
		b.WriteString(nl)
		b.WriteString("  ")
		b.WriteString(tui.Blue("ℹ"))
		// Format: found/total (e.g. 15/1353). Selection shown separately when useful.
		found := totalHits
		total := catalogTotal
		if total <= 0 {
			total = found
		}
		if found == 0 {
			b.WriteString(fmt.Sprintf("  0/%d", total))
		} else if selectedIdx >= 0 && selectedIdx < len(results) && found > 1 {
			// "3 · 15/1353" — cursor position among matches, then found/total
			b.WriteString(fmt.Sprintf("  %d · %d/%d", selectedIdx+1, found, total))
		} else {
			b.WriteString(fmt.Sprintf("  %d/%d", found, total))
		}
		b.WriteString("  ·  ")
		b.WriteString(tui.Yellow("↑/↓"))
		b.WriteString(" move")
		b.WriteString("  ·  ")
		b.WriteString(tui.Yellow("Enter"))
		b.WriteString(" install")
		b.WriteString("  ·  ")
		b.WriteString(tui.Yellow("Esc"))
		b.WriteString(" quit")
		b.WriteString(nl)

		fmt.Print(b.String())
	}

	// Initial search (empty query → top of catalog)
	refreshSearch()
	render()

	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)
	go func() {
		for range winch {
			render()
		}
	}()

	buf := make([]byte, 64)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil {
			return err
		}
		key := buf[:n]

		// Helper: run install for current selection, then ALWAYS return to search UI
		// (including when the user cancels any prompt during install).
		doInstall := func() {
			if selectedIdx < 0 || selectedIdx >= len(results) {
				return
			}
			app := *results[selectedIdx].Entry
			if isAppInstalled(app, installedSet) {
				return
			}
			fmt.Print(showCursor)
			_ = term.Restore(fd, oldState)
			fmt.Print(clear)

			errInstall := installCatalogApp(eng.mirror, app)
			installedSet = getInstalledExecutables()

			cancelled := errInstall != nil && isInstallCancelled(errInstall)
			if errInstall != nil && !cancelled {
				fmt.Printf("%s  %s\n", tui.Red("✗"), errInstall.Error())
			}
			if cancelled {
				fmt.Printf("\n%s  Install cancelled\n", tui.Blue("ℹ"))
			}

			fmt.Printf("\n%s  Press Enter to return to search…\n", tui.Blue("→"))
			waitEnter()

			var errRaw error
			oldState, errRaw = term.MakeRaw(fd)
			if errRaw != nil {
				fmt.Printf("%s  Could not restore search UI (%v). Exiting search.\n", tui.Yellow("!"), errRaw)
				err = errRaw
				return
			}
			fmt.Print(hideCursor)
			fmt.Print(clear)
			render()
		}

		// Escape / CSI sequences (arrows, PgUp/Dn, F3)
		if len(key) >= 3 && key[0] == 27 {
			// SS3: ESC O R = F3
			if key[1] == 79 && key[2] == 82 {
				doInstall()
				if err != nil {
					return fmt.Errorf("failed to set raw mode: %w", err)
				}
				continue
			}
			// CSI: ESC [ ...
			if key[1] == 91 {
				switch key[2] {
				case 65: // Up
					if selectedIdx > 0 {
						selectedIdx--
						render()
					}
				case 66: // Down
					if selectedIdx < len(results)-1 {
						selectedIdx++
						render()
					}
				case 53: // PgUp
					_, _, listHeight := layout(termSize())
					selectedIdx -= listHeight
					if selectedIdx < 0 {
						selectedIdx = 0
					}
					render()
				case 54: // PgDn
					_, _, listHeight := layout(termSize())
					selectedIdx += listHeight
					if selectedIdx >= len(results) {
						selectedIdx = len(results) - 1
					}
					if selectedIdx < 0 {
						selectedIdx = 0
					}
					render()
				case 49: // ESC [ 1 3 ~ = F3 (xterm)
					if len(key) >= 5 && key[3] == 51 && key[4] == 126 {
						doInstall()
						if err != nil {
							return fmt.Errorf("failed to set raw mode: %w", err)
						}
					}
				}
				continue
			}
		}

		switch key[0] {
		case 13, 10: // Enter → install selected
			doInstall()
			if err != nil {
				return fmt.Errorf("failed to set raw mode: %w", err)
			}
		case 9: // Tab — keep as alias for install
			doInstall()
			if err != nil {
				return fmt.Errorf("failed to set raw mode: %w", err)
			}
		case 27: // Esc — clear TUI so shell prompt is clean
			fmt.Print(clear)
			fmt.Print(showCursor)
			term.Restore(fd, oldState)
			return exceptions.ErrUserAborted
		case 127, 8: // Backspace
			if len(query) > 0 {
				r := []rune(query)
				query = string(r[:len(r)-1])
				refreshSearch()
				render()
			}
		case 3: // Ctrl+C — clear TUI so shell prompt is clean
			fmt.Print(clear)
			fmt.Print(showCursor)
			term.Restore(fd, oldState)
			return exceptions.ErrInterrupt
		default:
			// UTF-8 / Cyrillic / any printable Unicode (raw mode may deliver multi-byte)
			added := false
			for _, r := range string(key) {
				if r == unicode.ReplacementChar {
					continue
				}
				if unicode.IsPrint(r) && !unicode.IsControl(r) {
					query += string(r)
					added = true
				}
			}
			if added {
				refreshSearch()
				render()
			}
		}
	}
}




func isInstallCancelled(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, exceptions.ErrSilenceRequested) ||
		errors.Is(err, exceptions.ErrUserAborted) ||
		errors.Is(err, exceptions.ErrInterrupt) {
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, s := range []string{"interrupt", "aborted", "cancelled", "canceled", "silence"} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

func waitEnter() {
	buf := make([]byte, 1)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			return
		}
		if buf[0] == 10 || buf[0] == 13 {
			return
		}
	}
}

func formatPreviewPanel(app types.AppmanIndex, col int, installedSet map[string]struct{}) string {
	isInstalled := isAppInstalled(app, installedSet)

	if col < 18 {
		col = 18
	}
	var b strings.Builder

	// Title + installed mark
	b.WriteString(app.Name)
	if isInstalled {
		b.WriteString("  ✓")
	}
	b.WriteString("\n")
	rule := col
	if rule > 40 {
		rule = 40
	}
	b.WriteString(strings.Repeat("─", rule))
	b.WriteString("\n")

	row := func(k, v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		maxV := col - 12
		if maxV < 8 {
			maxV = 8
		}
		b.WriteString(fmt.Sprintf("%-11s %s\n", k, trunc(v, maxV)))
	}

	if isInstalled {
		row("Status", "✓ installed")
	} else {
		row("Status", "not installed")
	}

	if app.Maintainer != "" {
		row("Maintainer", app.Maintainer)
	}
	if len(app.Categories) > 0 {
		row("Category", strings.Join(app.Categories, ", "))
	}

	summary := stripTags(app.Summary)
	if summary != "" && !strings.EqualFold(strings.TrimSpace(summary), strings.TrimSpace(app.Name)) {
		b.WriteString("\n")
		maxS := col
		if maxS < 16 {
			maxS = 16
		}
		for _, line := range splitPreviewLines(summary, maxS) {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	if len(app.Links) > 0 {
		b.WriteString("\n")
		links := append([]types.AppmanSource(nil), app.Links...)
		sort.SliceStable(links, func(i, j int) bool {
			return linkTypeRank(links[i].Type) < linkTypeRank(links[j].Type)
		})
		for _, l := range links {
			typ := l.Type
			if typ == "" {
				typ = "Link"
			}
			row(typ, l.URL)
		}
	}

	b.WriteString("\n")
	if isInstalled {
		b.WriteString("✓ already installed")
	} else {
		b.WriteString("Enter · install")
	}
	return b.String()
}


func splitPreviewLines(str string, size int) []string {
	if size < 8 {
		size = 40
	}
	var out []string
	rest := str
	for rest != "" {
		// Take a prefix whose visible width <= size
		rs := []rune(rest)
		lo, hi := 1, len(rs)
		best := 1
		for lo <= hi {
			mid := (lo + hi) / 2
			w := tui.VisibleWidth(string(rs[:mid]))
			if w <= size {
				best = mid
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		out = append(out, string(rs[:best]))
		rest = string(rs[best:])
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}


// RunSearchByName runs a non-interactive search by name.
func RunSearchByName(mirror string, apps []types.AppmanIndex, name string) error {
	return RunSearchByNameFiltered(mirror, apps, name, "")
}

// RunSearchByNameFiltered runs non-interactive search with optional category filter.
func RunSearchByNameFiltered(mirror string, apps []types.AppmanIndex, name, filter string) error {
	// Prefer engine when filter is set or for consistent ranking
	if filter != "" || name != "" {
		eng, err := NewSearchEngine(mirror, DefaultEngineOptions())
		if err == nil {
			if err := eng.BuildIndex(apps); err == nil {
				opts := engine.SearchOptions{
					Query:  name,
					Limit:  100,
					Filter: filter,
					Fields: []string{"name", "id", "summary", "category", "maintainer"},
				}
				result, err := eng.Search(opts)
				if err == nil {
					return presentSearchResults(mirror, name, filter, result.Entries)
				}
			}
		}
	}

	// Fallback: simple name scan (no filter engine)
	q := strings.ToLower(strings.TrimSpace(name))
	var exact, partial []types.AppmanIndex

	for _, app := range apps {
		if filter != "" && !appMatchesCategoryFilter(app, filter) {
			continue
		}
		n := strings.ToLower(app.Name)
		id := strings.ToLower(app.ID)
		if q == "" {
			partial = append(partial, app)
			continue
		}
		if n == q || id == q {
			exact = append(exact, app)
			continue
		}
		catHit := false
		for _, c := range app.Categories {
			if strings.Contains(strings.ToLower(c), q) {
				catHit = true
				break
			}
		}
		if strings.Contains(n, q) || strings.Contains(id, q) || catHit {
			partial = append(partial, app)
		}
	}

	sort.SliceStable(exact, func(i, j int) bool {
		return strings.ToLower(exact[i].Name) < strings.ToLower(exact[j].Name)
	})
	sort.SliceStable(partial, func(i, j int) bool {
		return strings.ToLower(partial[i].Name) < strings.ToLower(partial[j].Name)
	})
	matches := append(exact, partial...)

	if len(matches) == 0 {
		fmt.Printf("\n%s  No apps matching %q\n", tui.Yellow("◆"), name)
		fmt.Printf("  Try interactive search:  %s\n\n", tui.Yellow("appman search"))
		return nil
	}

	if len(matches) == 1 {
		printAppDetails(mirror, matches[0])
		return nil
	}

	// ── Header ──────────────────────────────────────────
	fmt.Printf("\n%s  Results for %s\n", tui.Blue("◆"), tui.Yellow(name))
	fmt.Printf("  %d match(es)  ·  exact first, then partial\n", len(matches))
	fmt.Println(tui.Blue(strings.Repeat("─", 60)))
	fmt.Println()

	tbl := tui.NewTable(
		tui.Blue("NAME"),
		tui.Blue("CATEGORY"),
		tui.Blue("MAINTAINER"),
		tui.Blue("SUMMARY"),
	)
	const maxRows = 25
	for i, app := range matches {
		if i >= maxRows {
			break
		}
		cat := "—"
		if len(app.Categories) > 0 {
			cat = app.Categories[0]
		}
		summary := stripTags(app.Summary)
		if summary == "" {
			summary = "—"
		}
		tbl.AddRow(
			tui.Yellow(app.Name),
			cat,
			orDash(app.Maintainer),
			trunc(summary, 42),
		)
	}
	tbl.Render()

	if len(matches) > maxRows {
		fmt.Printf("\n%s  … and %d more — refine the query\n", tui.Blue("ℹ"), len(matches)-maxRows)
	}

	fmt.Printf("\n%s\n", tui.Blue("Next steps"))
	limit := 5
	if len(matches) < limit {
		limit = len(matches)
	}
	for i := 0; i < limit; i++ {
		tok := installToken(matches[i])
		fmt.Printf("  %s\n", tui.Green("appman install "+tok))
	}
	if len(matches) > limit {
		fmt.Printf("  %s\n", tui.Yellow("…"))
	}
	fmt.Printf("\n%s  Card for one app:  %s\n\n",
		tui.Blue("ℹ"), tui.Yellow("appman search <exact-name>"))
	return nil
}

// Helper functions
func installToken(app types.AppmanIndex) string {
	name := strings.TrimSpace(app.Name)
	if name == "" {
		return strings.ToLower(app.ID)
	}
	return strings.ToLower(name)
}


// installCatalogApp installs an app discovered in search.
// Tries the Appman catalog first; if core.json is missing/empty, falls back to
// a GitHub link from the catalog entry (same as: appman install --github -f owner/repo).
func installCatalogApp(mirror string, app types.AppmanIndex) error {
	token := installToken(app)
	if token == "" {
		return fmt.Errorf("cannot determine install name for %s", app.Name)
	}
	if isAppInstalled(app, getInstalledExecutables()) {
		fmt.Printf("%s  %s is already installed\n", tui.Green("✓"), tui.Yellow(token))
		return nil
	}

	cfgPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("config path: %w", err)
	}
	cfg, err := config.NewAppmanConfig(cfgPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	fmt.Printf("\n%s  Install %s\n\n", tui.Blue("◆"), tui.Yellow(token))

	// 1) Catalog install (appman index / core.json)
	opts := types.InstallOptions{
		Name:        token,
		Executable:  token,
		Silent:      false,
		SelectFirst: false,
	}
	err = appimage.Install(context.Background(), opts, *cfg)
	if err == nil {
		return nil
	}

	// 2) Fallback: GitHub from catalog links
	gh := githubSlugFromApp(app)
	if gh == "" {
		return err
	}
	// Only fall back for catalog-empty / no-candidate style failures
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "does not provide any candidate") &&
		!strings.Contains(msg, "no source") &&
		!strings.Contains(msg, "not found") &&
		!strings.Contains(msg, "404") {
		return err
	}

	fmt.Printf("%s  Catalog has no install candidate — trying GitHub %s\n\n",
		tui.Blue("ℹ"), tui.Yellow(gh))

	opts = types.InstallOptions{
		Name:        token,
		Executable:  token,
		FromGithub:  true,
		From:        gh,
		Silent:      false,
		SelectFirst: false,
	}
	return appimage.Install(context.Background(), opts, *cfg)
}

// githubSlugFromApp returns "owner/repo" from catalog links, if present.
func githubSlugFromApp(app types.AppmanIndex) string {
	for _, l := range app.Links {
		typ := strings.ToLower(strings.TrimSpace(l.Type))
		url := strings.TrimSpace(l.URL)
		if url == "" {
			continue
		}
		if typ == "github" || strings.Contains(strings.ToLower(url), "github.com/") {
			url = strings.TrimPrefix(url, "https://github.com/")
			url = strings.TrimPrefix(url, "http://github.com/")
			url = strings.Trim(url, "/")
			parts := strings.Split(url, "/")
			if len(parts) >= 2 {
				return parts[0] + "/" + parts[1]
			}
			// already owner/repo
			if strings.Count(url, "/") == 1 {
				return url
			}
		}
	}
	return ""
}


// promptInstallIfWanted asks the user whether to install now (TTY only).
func promptInstallIfWanted(mirror string, app types.AppmanIndex) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return nil
	}
	fmt.Printf("\n%s  Install %s now? [y/N] ", tui.Blue("?"), tui.Yellow(installToken(app)))
	var line string
	_, _ = fmt.Scanln(&line)
	line = strings.TrimSpace(strings.ToLower(line))
	if line != "y" && line != "yes" {
		return nil
	}
	return installCatalogApp(mirror, app)
}

// getInstalledExecutables returns a set of installed app executable names (lowercase).
func getInstalledExecutables() map[string]struct{} {
	cfg, err := config.NewAppmanDefaultConfig()
	if err != nil {
		return make(map[string]struct{})
	}
	installedApps, err := appimage.List(*cfg)
	if err != nil {
		return make(map[string]struct{})
	}
	executables := make(map[string]struct{}, len(installedApps))
	for _, app := range installedApps {
		executables[strings.ToLower(app.Executable)] = struct{}{}
	}
	return executables
}

// isAppInstalled checks if an app from the catalog is already installed.
func isAppInstalled(app types.AppmanIndex, installedExecutables map[string]struct{}) bool {
	token := installToken(app)
	_, exists := installedExecutables[token]
	return exists
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func trunc(s string, max int) string {
	return tui.Truncate(s, max)
}

func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func printAppDetails(mirror string, app types.AppmanIndex) {
	installName := installToken(app)
	summary := stripTags(app.Summary)

	// Check if installed
	installedExecutables := getInstalledExecutables()
	isInstalled := isAppInstalled(app, installedExecutables)

	// Version/size only here (not in interactive preview) — avoids UI lag
	hint := fetchReleaseHint(mirror, app.Name)
	if hint == nil {
		hint = fetchGitHubReleaseHint(app)
	}

	// ── Header ──────────────────────────────────────────
	fmt.Println()
	nameDisplay := tui.Yellow(app.Name)
	if isInstalled {
		nameDisplay = tui.Green(app.Name + " ✓ installed")
	}
	fmt.Printf("%s %s\n", tui.Blue("◆"), nameDisplay)
	if summary != "" && !strings.EqualFold(strings.TrimSpace(summary), strings.TrimSpace(app.Name)) {
		fmt.Printf("  %s\n", trunc(summary, 72))
	}
	fmt.Println(tui.Blue(strings.Repeat("─", 56)))

	// ── Package ─────────────────────────────────────────
	fmt.Println()
	fmt.Printf("%s\n", tui.Blue("Package"))
	if hint != nil && hint.Version != "" {
		detailRow("Version", tui.Green(hint.Version))
	}
	if hint != nil && hint.Size != "" {
		detailRow("Size", hint.Size)
	}
	if hint != nil && hint.Asset != "" {
		detailRow("Asset", trunc(hint.Asset, 48))
	}
	if app.Maintainer != "" {
		detailRow("Maintainer", app.Maintainer)
	}
	if len(app.Categories) > 0 {
		detailRow("Categories", strings.Join(app.Categories, ", "))
	}

	// ── Links (sorted) ──────────────────────────────────
	if len(app.Links) > 0 {
		fmt.Println()
		fmt.Printf("%s\n", tui.Blue("Links"))
		links := append([]types.AppmanSource(nil), app.Links...)
		sort.SliceStable(links, func(i, j int) bool {
			return linkTypeRank(links[i].Type) < linkTypeRank(links[j].Type)
		})
		for _, l := range links {
			typ := l.Type
			if typ == "" {
				typ = "url"
			}
			fmt.Printf("  %s  %s\n", tui.PadRight(typ, 10), l.URL)
		}
	}

	// ── Status ──────────────────────────────────────────
	fmt.Println()
	fmt.Printf("%s\n", tui.Blue("Status"))
	if isInstalled {
		detailRow("Installed", tui.Green("yes  ✓"))
	} else {
		detailRow("Installed", tui.Yellow("no"))
	}

	// ── Actions ─────────────────────────────────────────
	fmt.Println()
	fmt.Printf("%s\n", tui.Blue("Actions"))
	if isInstalled {
		fmt.Printf("  %s  Already installed — install is not available\n", tui.Green("✓"))
		fmt.Printf("  Update    %s\n", tui.Yellow("appman update "+installName))
		fmt.Printf("  Remove    %s\n", tui.Yellow("appman remove "+installName))
	} else {
		fmt.Printf("  Install   %s\n", tui.Green("appman install "+installName))
		if err := promptInstallIfWanted(mirror, app); err != nil {
			fmt.Printf("%s  %s\n", tui.Red("✗"), err.Error())
		}
	}
	fmt.Println()
}


func detailRow(label, value string) {
	fmt.Printf("  %s  %s\n", tui.PadRight(label, 12), value)
}

func linkTypeRank(t string) int {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "github":
		return 0
	case "download":
		return 1
	case "website", "home", "homepage":
		return 2
	default:
		return 10
	}
}



// presentSearchResults prints engine or fallback matches in the standard layout.
func presentSearchResults(mirror, query, filter string, entries []engine.ScoredEntry) error {
	// Get installed apps to mark them in results
	installedExecutables := getInstalledExecutables()

	if len(entries) == 0 {
		msg := query
		if msg == "" {
			msg = filter
		}
		fmt.Printf("\n%s  No apps matching %q\n", tui.Yellow("◆"), msg)
		if filter != "" {
			fmt.Printf("  Active filter: %s\n", tui.Blue(filter))
		}
		fmt.Printf("  Try:  %s\n\n", tui.Yellow("appman search --list-categories"))
		return nil
	}

	// Exact name / install-token match → detail card
	q := strings.TrimSpace(query)
	if q != "" {
		for _, se := range entries {
			if se.Entry == nil {
				continue
			}
			if strings.EqualFold(se.Entry.Name, q) || strings.EqualFold(installToken(*se.Entry), q) {
				printAppDetails(mirror, *se.Entry)
				return nil
			}
		}
	}

	if len(entries) == 1 {
		printAppDetails(mirror, *entries[0].Entry)
		return nil
	}

	title := query
	if title == "" {
		title = filter
	}
	fmt.Printf("\n%s  Results for %s\n", tui.Blue("◆"), tui.Yellow(title))
	if filter != "" && query != "" {
		fmt.Printf("  Filter: %s  ·  %d match(es)\n", tui.Blue(filter), len(entries))
	} else {
		fmt.Printf("  %d match(es)\n", len(entries))
	}
	fmt.Println(tui.Blue(strings.Repeat("─", 60)))
	fmt.Println()

	tbl := tui.NewTable(
		tui.Blue("NAME"),
		tui.Blue("CATEGORY"),
		tui.Blue("MAINTAINER"),
		tui.Blue("SUMMARY"),
		tui.Blue("STATUS"),
	)
	const maxRows = 25
	for i, se := range entries {
		if i >= maxRows {
			break
		}
		app := *se.Entry
		cat := "—"
		if len(app.Categories) > 0 {
			cat = app.Categories[0]
		}
		summary := stripTags(app.Summary)
		if summary == "" {
			summary = "—"
		}
		
		// Check if installed
		isInstalled := isAppInstalled(app, installedExecutables)
		status := tui.Yellow("—")
		nameDisplay := tui.Yellow(app.Name)
		if isInstalled {
			status = tui.Green("✓ installed")
			nameDisplay = tui.Green(app.Name)
		}
		
		tbl.AddRow(
			nameDisplay,
			cat,
			orDash(app.Maintainer),
			trunc(summary, 42),
			status,
		)
	}
	tbl.Render()

	if len(entries) > maxRows {
		fmt.Printf("\n%s  … and %d more — refine the query\n", tui.Blue("ℹ"), len(entries)-maxRows)
	}

	fmt.Printf("\n%s\n", tui.Blue("Next steps"))
	limit := 5
	if len(entries) < limit {
		limit = len(entries)
	}
	for i := 0; i < limit; i++ {
		app := *entries[i].Entry
		if isAppInstalled(app, installedExecutables) {
			fmt.Printf("  %s\n", tui.Blue("appman update "+installToken(app)))
		} else {
			fmt.Printf("  %s\n", tui.Green("appman install "+installToken(app)))
		}
	}
	if len(entries) > limit {
		fmt.Printf("  %s\n", tui.Yellow("…"))
	}
	fmt.Printf("\n%s  Card:  %s\n\n", tui.Blue("ℹ"), tui.Yellow("appman search <exact-name>"))
	return nil
}

// appMatchesCategoryFilter is a simple fallback for category:x | category:y filters.
func appMatchesCategoryFilter(app types.AppmanIndex, filter string) bool {
	if filter == "" {
		return true
	}
	// Extract category values from "category:foo | category:bar"
	parts := strings.FieldsFunc(filter, func(r rune) bool {
		return r == '|' || r == ' '
	})
	var cats []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "|" || p == "" {
			continue
		}
		if i := strings.Index(p, ":"); i >= 0 {
			field := strings.ToLower(p[:i])
			if field == "category" || field == "cat" {
				cats = append(cats, strings.ToLower(p[i+1:]))
			}
		}
	}
	if len(cats) == 0 {
		return true
	}
	for _, c := range app.Categories {
		cl := strings.ToLower(c)
		for _, want := range cats {
			if cl == want || strings.Contains(cl, want) {
				return true
			}
		}
	}
	return false
}

func computeIndexVersion(mirror string) string {
	// Simple version based on mirror URL
	h := uint32(2166136261)
	for _, b := range []byte(mirror) {
		h = (h ^ uint32(b)) * 16777619
	}
	return fmt.Sprintf("%x", h)
}