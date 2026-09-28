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
		EnableFuzzy:    true,
		ScoringWeights: nil, // use defaults
	}
}

// Search performs a search with the given options.
func (e *Engine) Search(opts engine.SearchOptions) (engine.SearchResult, error) {
	return e.engine.Search(opts)
}

// SearchStreaming performs a streaming search.
func (e *Engine) SearchStreaming(opts engine.SearchOptions) <-chan engine.ScoredEntry {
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

	resp, err := http.DefaultClient.Do(req)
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
// Layout adapts to the current terminal size on every redraw.
// Style matches the rest of appman: Blue headers/labels, Yellow emphasis, Green actions.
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
	selectedIdx := 0
	results := []engine.ScoredEntry{}
	var uiMu sync.Mutex

	// termSize reads the live terminal dimensions (adapts on resize).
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

	// layout derives column widths from terminal width.
	// Returns listW, prevW, listHeight.
	layout := func(width, height int) (listW, prevW, listHeight int) {
		// header(3) + footer(2)
		listHeight = height - 5
		if listHeight < 4 {
			listHeight = 4
		}
		// Preview only when there is room (≥ 90 cols comfortable, ≥ 72 minimal)
		if width >= 72 {
			listW = width * 52 / 100
			if listW < 28 {
				listW = 28
			}
			if listW > width-26 {
				listW = width - 26
			}
			prevW = width - listW - 1 // 1 for │
		} else {
			listW = width
			prevW = 0
		}
		return listW, prevW, listHeight
	}

	fit := func(s string, max int) string {
		if max < 1 {
			return ""
		}
		r := []rune(s)
		if len(r) <= max {
			return s
		}
		if max == 1 {
			return "…"
		}
		return string(r[:max-1]) + "…"
	}

	updateResults := func(listHeight int) {
		opts := engine.SearchOptions{
			Query:  query,
			Limit:  listHeight,
			Filter: categoryFilter,
			Fields: []string{"name", "id", "summary", "category", "maintainer"},
		}
		result, _ := eng.Search(opts)
		results = result.Entries
		if selectedIdx >= len(results) {
			selectedIdx = len(results) - 1
		}
		if selectedIdx < 0 {
			selectedIdx = 0
		}
	}

	// listRow builds one left-panel row: "► Name · Category"
	listRow := func(i int, entry engine.ScoredEntry, listW int) string {
		name := entry.Entry.Name
		cat := "—"
		if len(entry.Entry.Categories) > 0 {
			cat = entry.Entry.Categories[0]
		}

		inner := listW - 2 // after "► "/"  "
		// Category takes ~30% of remaining, min 8 max 14
		catW := inner * 30 / 100
		if catW < 8 {
			catW = 8
		}
		if catW > 14 {
			catW = 14
		}
		nameW := inner - catW - 1
		if nameW < 10 {
			// too narrow for category column
			nameW = inner
			catW = 0
		}

		namePart := fit(name, nameW)
		catPart := ""
		if catW > 0 {
			catPart = fit(cat, catW)
		}

		var row string
		if i == selectedIdx {
			row = tui.Green("►") + " " + tui.Yellow(tui.PadRight(namePart, nameW))
			if catW > 0 {
				row += " " + tui.Blue(tui.PadRight(catPart, catW))
			}
		} else {
			row = "  " + tui.PadRight(namePart, nameW)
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
		raw := formatPreviewPanel(app, prevW-1)
		lines := strings.Split(raw, "\n")
		out := make([]string, 0, listHeight)
		for _, ln := range lines {
			// Don't double-fit ANSI-heavy lines by rune count of whole string;
			// formatPreviewPanel already truncates values.
			out = append(out, ln)
			if len(out) >= listHeight {
				break
			}
		}
		return out
	}

	render := func() {
		uiMu.Lock()
		defer uiMu.Unlock()

		width, height := termSize()
		listW, prevW, listHeight := layout(width, height)
		updateResults(listHeight)

		var b strings.Builder
		b.WriteString(clear)

		// ── Header ──────────────────────────────────────
		b.WriteString(tui.Blue("◆"))
		b.WriteString(" ")
		b.WriteString(tui.Yellow("Search"))
		if categoryFilter != "" {
			// Show human-friendly category, not engine syntax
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

		// ── Column titles (list side) ───────────────────
		// Only when list is wide enough
		// (drawn as first body logic via empty — skip dedicated header row to save space)

		// ── Body: list │ preview ────────────────────────
		pLines := previewRows(prevW, listHeight)
		for i := 0; i < listHeight; i++ {
			var left string
			if len(results) == 0 && i == 0 {
				left = tui.PadRight("  "+tui.Yellow("No matches"), listW)
			} else if i < len(results) {
				left = listRow(i, results[i], listW)
			} else {
				left = strings.Repeat(" ", listW)
			}
			b.WriteString(left)

			if prevW > 0 {
				b.WriteString(tui.Blue("│"))
				right := ""
				if i < len(pLines) {
					right = pLines[i]
				}
				// Pad preview cell to fill panel (prevents bleed)
				b.WriteString(tui.PadRight(right, prevW))
			}
			b.WriteString(nl)
		}

		// ── Footer ──────────────────────────────────────
		b.WriteString(tui.Blue(strings.Repeat("─", width)))
		b.WriteString(nl)
		b.WriteString("  ")
		b.WriteString(tui.Blue("ℹ"))
		b.WriteString(fmt.Sprintf("  %d result(s)", len(results)))
		b.WriteString("  ·  ")
		b.WriteString(tui.Yellow("↑/↓"))
		b.WriteString(" move")
		b.WriteString("  ·  ")
		b.WriteString(tui.Yellow("Enter"))
		b.WriteString(" open")
		b.WriteString("  ·  ")
		b.WriteString(tui.Yellow("Esc"))
		b.WriteString(" cancel")
		b.WriteString(nl)

		fmt.Print(b.String())
	}

	render()

	// Redraw on terminal resize (SIGWINCH)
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

		if len(key) >= 3 && key[0] == 27 && key[1] == 91 {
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
			}
			continue
		}

		switch key[0] {
		case 13, 10: // Enter
			if selectedIdx >= 0 && selectedIdx < len(results) {
				fmt.Print(showCursor)
				term.Restore(fd, oldState)
				fmt.Print(clear)
				printAppDetails(eng.mirror, *results[selectedIdx].Entry)
				return nil
			}
		case 27: // Esc
			fmt.Print(showCursor)
			return exceptions.ErrUserAborted
		case 127, 8: // Backspace
			if len(query) > 0 {
				r := []rune(query)
				query = string(r[:len(r)-1])
				selectedIdx = 0
				render()
			}
		case 3: // Ctrl+C
			fmt.Print(showCursor)
			return exceptions.ErrInterrupt
		default:
			if key[0] >= 32 && key[0] <= 126 {
				query += string(key[0])
				selectedIdx = 0
				render()
			}
		}
	}
}

// formatPreviewPanel builds the right-hand panel for the selected list entry.
// Catalog data only — no network. Style aligned with printAppDetails.
func formatPreviewPanel(app types.AppmanIndex, col int) string {
	// Check if installed
	installedExecutables := getInstalledExecutables()
	isInstalled := isAppInstalled(app, installedExecutables)

	if col < 18 {
		col = 18
	}
	var b strings.Builder

	// Title
	nameDisplay := app.Name
	if isInstalled {
		nameDisplay += " ✓"
	}
	b.WriteString(nameDisplay)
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
		// Truncate value to remaining width
		maxV := col - 12
		if maxV < 8 {
			maxV = 8
		}
		b.WriteString(fmt.Sprintf("%-11s %s\n", k, trunc(v, maxV)))
	}

	if isInstalled {
		row("Status", "installed")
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
		b.WriteString("Enter · details (update available)")
	} else {
		b.WriteString("Enter · full details (install)")
	}
	return b.String()
}

func splitPreviewLines(str string, size int) []string {
	if size < 8 {
		size = 40
	}
	runes := []rune(str)
	var out []string
	for i := 0; i < len(runes); i += size {
		end := i + size
		if end > len(runes) {
			end = len(runes)
		}
		out = append(out, string(runes[i:end]))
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
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return string(r[:max-1]) + "…"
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
		nameDisplay = tui.Green(app.Name + " " + tui.Green("✓ installed"))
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

	// ── Actions ─────────────────────────────────────────
	fmt.Println()
	fmt.Printf("%s\n", tui.Blue("Actions"))
	if isInstalled {
		fmt.Printf("  Update    %s\n", tui.Green("appman update "+installName))
		fmt.Printf("  Search    %s\n", tui.Yellow("appman search "+installName))
	} else {
		fmt.Printf("  Install   %s\n", tui.Green("appman install "+installName))
		fmt.Printf("  Search    %s\n", tui.Yellow("appman search "+installName))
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
		status := ""
		nameDisplay := tui.Yellow(app.Name)
		if isInstalled {
			status = tui.Green("✓ installed")
			nameDisplay = tui.Green(app.Name) // Green for installed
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