// Package search provides interactive fuzzy search for AppImages in the Appman index.
package search

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"appman/exceptions"
	"appman/tui"
	"appman/types"
	"github.com/buger/jsonparser"
	"github.com/ktr0731/go-fuzzyfinder"
)

// releaseHint is optional latest-release metadata from the catalog / GitHub.
type releaseHint struct {
	Version string
	Size    string
	Asset   string
}

// WithCli launches an interactive fuzzy search for AppImages in the Appman catalog.
func WithCli(mirror string) error {
	return WithCliAndName(mirror, "")
}

// WithCliAndName launches search. If name is set, lists matches; otherwise opens fuzzy finder.
func WithCliAndName(mirror, name string) error {
	apps, err := fetchCatalog(mirror)
	if err != nil {
		return err
	}

	sort.SliceStable(apps, func(i, j int) bool {
		return strings.ToLower(apps[i].Name) < strings.ToLower(apps[j].Name)
	})

	if name != "" {
		return searchByName(mirror, apps, name)
	}

	idx, err := fuzzyfinder.Find(
		apps,
		func(i int) string {
			return apps[i].Name
		},
		fuzzyfinder.WithPromptString("Search › "),
		fuzzyfinder.WithPreviewWindow(func(i, w, h int) string {
			if i < 0 || i >= len(apps) {
				return ""
			}
			return formatPreview(apps[i], w, h)
		}),
	)
	if err != nil {
		if errors.Is(err, fuzzyfinder.ErrAbort) {
			return exceptions.ErrUserAborted
		}
		if strings.Contains(strings.ToLower(err.Error()), "abort") {
			return exceptions.ErrUserAborted
		}
		return fmt.Errorf("search: %w", err)
	}

	printAppDetails(mirror, apps[idx])
	return nil
}

func fetchCatalog(mirror string) ([]types.AppmanIndex, error) {
	targetURL := fmt.Sprintf("%s/%s", strings.TrimRight(mirror, "/"), "index.min.json")
	logger.Debugf("Fetching %s", targetURL)

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, fmt.Errorf("unsupported URL scheme: %s", parsedURL.Scheme)
	}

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



// formatPreview builds the fuzzy-finder side panel from catalog data only.
// No network I/O — must stay instant while the user scrolls.
func formatPreview(app types.AppmanIndex, width, height int) string {
	col := width/2 - 4
	if col < 28 {
		col = 32
	}

	var b strings.Builder

	// Title
	b.WriteString(app.Name)
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", min(col, 44)))
	b.WriteString("\n\n")

	if app.Maintainer != "" {
		b.WriteString(fmt.Sprintf("%-11s %s\n", "Maintainer", app.Maintainer))
	}
	if len(app.Categories) > 0 {
		b.WriteString(fmt.Sprintf("%-11s %s\n", "Category", strings.Join(app.Categories, ", ")))
	}

	summary := stripTags(app.Summary)
	if summary != "" && !strings.EqualFold(strings.TrimSpace(summary), strings.TrimSpace(app.Name)) {
		b.WriteString("\n")
		for _, line := range splitByWidth(summary, col) {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	if len(app.Links) > 0 {
		b.WriteString("\n")
		for _, l := range app.Links {
			typ := l.Type
			if typ == "" {
				typ = "Link"
			}
			b.WriteString(fmt.Sprintf("%-11s %s\n", typ, trunc(l.URL, col-12)))
		}
	}
	b.WriteString("\n")
	b.WriteString("Enter · details (version, size)\n")
	b.WriteString("Esc   · cancel")
	return b.String()
}


func printAppDetails(mirror string, app types.AppmanIndex) {
	installName := installToken(app)

	// Show a short "loading" style note only when we actually fetch
	hint := fetchReleaseHint(mirror, app.Name)
	if hint == nil {
		hint = fetchGitHubReleaseHint(app)
	}

	summary := stripTags(app.Summary)

	// ── Header ──────────────────────────────────────────
	fmt.Println()
	fmt.Printf("%s %s\n", tui.Blue("◆"), tui.Yellow(app.Name))
	if summary != "" && !strings.EqualFold(strings.TrimSpace(summary), strings.TrimSpace(app.Name)) {
		fmt.Printf("  %s\n", trunc(summary, 72))
	}
	fmt.Println(tui.Blue(strings.Repeat("─", 56)))

	// ── Meta (key facts first) ──────────────────────────
	fmt.Println()
	if hint != nil && hint.Version != "" {
		kv("Version", tui.Green(hint.Version))
	}
	if hint != nil && hint.Size != "" {
		kv("Size", hint.Size)
	}
	if app.Maintainer != "" {
		kv("Maintainer", app.Maintainer)
	}
	if len(app.Categories) > 0 {
		kv("Categories", strings.Join(app.Categories, ", "))
	}
	if hint != nil && hint.Asset != "" {
		kv("Asset", trunc(hint.Asset, 48))
	}

	// ── Links ───────────────────────────────────────────
	if len(app.Links) > 0 {
		fmt.Println()
		fmt.Printf("%s\n", tui.Blue("Links"))
		links := append([]types.AppmanSource(nil), app.Links...)
		sort.SliceStable(links, func(i, j int) bool {
			return links[i].Type < links[j].Type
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
	fmt.Printf("  Install   %s\n", tui.Green("appman install "+installName))
	fmt.Printf("  Search    %s\n", tui.Yellow("appman search --name "+installName))
	fmt.Println()
}

func kv(label, value string) {
	fmt.Printf("  %s  %s\n", tui.PadRight(label, 12), value)
}

func installToken(app types.AppmanIndex) string {
	name := strings.TrimSpace(app.Name)
	if name == "" {
		return strings.ToLower(app.ID)
	}
	return strings.ToLower(name)
}

func searchByName(mirror string, apps []types.AppmanIndex, name string) error {
	q := strings.ToLower(strings.TrimSpace(name))
	var exact, partial []types.AppmanIndex

	for _, app := range apps {
		n := strings.ToLower(app.Name)
		id := strings.ToLower(app.ID)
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

	// Exact matches first, then partial — each group sorted by name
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

	// Single exact (or single) hit → full detail card
	if len(matches) == 1 {
		printAppDetails(mirror, matches[0])
		return nil
	}

	// ── Results list ────────────────────────────────────
	fmt.Printf("\n%s  Search results for %s  ·  %d found\n",
		tui.Blue("◆"), tui.Yellow(name), len(matches))
	fmt.Println(tui.Blue(strings.Repeat("─", 56)))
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
		fmt.Printf("\n%s  … and %d more (narrow the query)\n", tui.Blue("ℹ"), len(matches)-maxRows)
	}

	// Compact install hints for top matches
	fmt.Printf("\n%s\n", tui.Blue("Quick install"))
	limit := 5
	if len(matches) < limit {
		limit = len(matches)
	}
	for i := 0; i < limit; i++ {
		fmt.Printf("  %s\n", tui.Green("appman install "+installToken(matches[i])))
	}
	if len(matches) > limit {
		fmt.Printf("  %s\n", tui.Yellow("…"))
	}
	fmt.Printf("\n%s  Full details:  %s\n\n",
		tui.Blue("ℹ"), tui.Yellow("appman search --name <exact-name>"))
	return nil
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func splitByWidth(str string, size int) []string {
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

// fetchReleaseHint tries catalog core.json for latest tag + asset size.
func fetchReleaseHint(mirror, appName string) *releaseHint {
	if mirror == "" || appName == "" {
		return nil
	}
	base := strings.TrimRight(mirror, "/")
	candidates := []string{
		appName,
		strings.ReplaceAll(appName, " ", "_"),
		strings.ToLower(appName),
	}

	client := &http.Client{Timeout: 2500 * time.Millisecond}
	for _, name := range candidates {
		u := fmt.Sprintf("%s/%s/core.json", base, url.PathEscape(name))
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		_ = resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			continue
		}
		if len(body) > 0 && body[0] == '<' {
			continue
		}
		if h := parseCoreJSONHint(body); h != nil {
			return h
		}
	}
	return nil
}

func parseCoreJSONHint(body []byte) *releaseHint {
	type cand struct {
		idx  int
		tag  string
		size string
		name string
	}
	var best *cand

	_ = jsonparser.ObjectEach(body, func(key, value []byte, _ jsonparser.ValueType, _ int) error {
		k := string(key)
		idx := 0
		for _, ch := range k {
			if ch < '0' || ch > '9' {
				return nil
			}
			idx = idx*10 + int(ch-'0')
		}
		tag, err := jsonparser.GetString(value, "tag")
		if err != nil || tag == "" {
			return nil
		}
		var size, assetName string
		assets, _, _, err := jsonparser.Get(value, "assets")
		if err == nil {
			_ = jsonparser.ObjectEach(assets, func(_, asset []byte, _ jsonparser.ValueType, _ int) error {
				n, _ := jsonparser.GetString(asset, "name")
				s, _ := jsonparser.GetString(asset, "size")
				if n == "" {
					return nil
				}
				if assetName == "" || strings.Contains(strings.ToLower(n), "appimage") {
					assetName = n
					size = s
				}
				return nil
			})
		}
		if best == nil || idx > best.idx {
			best = &cand{idx: idx, tag: tag, size: size, name: assetName}
		}
		return nil
	})

	if best == nil {
		return nil
	}
	return &releaseHint{Version: best.tag, Size: best.size, Asset: best.name}
}

// fetchGitHubReleaseHint uses the public GitHub API when the catalog has a GitHub link.
func fetchGitHubReleaseHint(app types.AppmanIndex) *releaseHint {
	var slug string
	for _, l := range app.Links {
		if strings.EqualFold(l.Type, "GitHub") && strings.Contains(l.URL, "/") {
			slug = strings.TrimPrefix(strings.TrimSpace(l.URL), "https://github.com/")
			slug = strings.Trim(slug, "/")
			break
		}
	}
	if slug == "" || strings.Count(slug, "/") != 1 {
		return nil
	}

	u := "https://api.github.com/repos/" + slug + "/releases/latest"
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			_ = resp.Body.Close()
		}
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil
	}

	tag, _ := jsonparser.GetString(body, "tag_name")
	var assetName, sizeStr string
	_, _ = jsonparser.ArrayEach(body, func(value []byte, _ jsonparser.ValueType, _ int, _ error) {
		n, _ := jsonparser.GetString(value, "name")
		if n == "" {
			return
		}
		lower := strings.ToLower(n)
		if !strings.Contains(lower, "appimage") && !strings.HasSuffix(lower, ".appimage") {
			return
		}
		sz, _ := jsonparser.GetInt(value, "size")
		assetName = n
		if sz > 0 {
			sizeStr = formatBytes(sz)
		}
	}, "assets")

	if tag == "" && assetName == "" {
		return nil
	}
	return &releaseHint{Version: tag, Size: sizeStr, Asset: assetName}
}

func formatBytes(b int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case b >= gb:
		return fmt.Sprintf("%.1f GB", float64(b)/float64(gb))
	case b >= mb:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(mb))
	case b >= kb:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(kb))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// silence unused import if utf8 not used after cleanup
