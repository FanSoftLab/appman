// Package search provides interactive fuzzy search for AppImages in the Appman index.
package search

import (
	"appman/internal/sanitize"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"appman/catalog"
	"appman/config"
	"appman/exceptions"
	"appman/internal/httpx"
	"appman/tui"
	"appman/types"
)

// releaseHint is optional latest-release metadata from the catalog / GitHub.
type releaseHint struct {
	Version string
	Size    string
	Asset   string
}

// CliOptions configures a search CLI invocation.
type CliOptions struct {
	Query          string
	Category       string // comma-separated categories (OR)
	ListCategories bool
}

// WithCli launches an interactive fuzzy search for AppImages in the Appman catalog.
func WithCli(mirror string) error {
	return WithCliOptions(mirror, CliOptions{})
}

// WithCliAndName launches search. If name is set, lists matches; otherwise opens fuzzy finder.
func WithCliAndName(mirror, name string) error {
	return WithCliOptions(mirror, CliOptions{Query: name})
}

// WithCliOptions launches search with query / category filter / list-categories.
func WithCliOptions(mirror string, opts CliOptions) error {
	// Catalog enablement
	localStore := ""
	if cfgPath, err := config.GetPath(); err == nil {
		if cfg, err := config.NewAppmanConfig(cfgPath); err == nil {
			localStore = cfg.LocalStore
		}
	}
	mgr, _ := catalog.NewManager(localStore)
	var settings catalog.Settings
	if mgr != nil {
		settings, _ = mgr.Settings()
	} else {
		settings = catalog.DefaultSettings()
	}
	if !settings.AnyEnabled() {
		fmt.Printf("\n%s  %s\n\n", tui.Red("✗"), catalog.NoCatalogsMessage())
		return nil
	}

	var apps []types.AppmanIndex
	// Official catalog
	if settings.OfficialEnabled {
		official, err := fetchCatalog(mirror)
		if err != nil {
			// Personal and remote catalogs are local files: search them anyway.
			if mgr == nil || len(catalog.CollectSearchEntries(mgr.Paths, settings)) == 0 {
				return err
			}
			fmt.Fprintf(os.Stderr, "%s  Official catalog is not available: %s\n", tui.Yellow("!"), sanitize.String(err.Error()))
		}
		apps = append(apps, official...)
	}
	// Personal + remote (personal wins on duplicate ids via CollectSearchEntries order + later merge)
	if mgr != nil {
		userApps := catalog.CollectSearchEntries(mgr.Paths, settings)
		// Prepend user apps so they appear first; dedupe by name against official
		if len(userApps) > 0 {
			seen := map[string]bool{}
			for _, a := range userApps {
				seen[strings.ToLower(a.Name)] = true
				seen[strings.ToLower(a.ID)] = true
			}
			merged := append([]types.AppmanIndex{}, userApps...)
			for _, a := range apps {
				key := strings.ToLower(a.Name)
				if seen[key] || seen[strings.ToLower(a.ID)] {
					continue
				}
				merged = append(merged, a)
			}
			apps = merged
		}
	}

	if len(apps) == 0 {
		fmt.Printf("\n%s  No apps available from enabled catalogs.\n\n", tui.Yellow("ℹ"))
		return nil
	}

	sort.SliceStable(apps, func(i, j int) bool {
		return strings.ToLower(apps[i].Name) < strings.ToLower(apps[j].Name)
	})

	if opts.ListCategories {
		return printCategories(apps)
	}

	filter := buildCategoryFilter(opts.Category)

	if opts.Query != "" || filter != "" {
		return RunSearchByNameFiltered(mirror, apps, opts.Query, filter)
	}

	eng, err := NewSearchEngine(mirror, DefaultEngineOptions())
	if err != nil {
		return err
	}

	if err := RunInteractiveSearchFiltered(eng, apps, filter); err != nil {
		if errors.Is(err, exceptions.ErrUserAborted) || strings.Contains(strings.ToLower(err.Error()), "abort") {
			return exceptions.ErrUserAborted
		}
		return fmt.Errorf("search: %w", err)
	}

	return nil
}

// buildCategoryFilter turns "Network,Utility" into "category:network,utility" (OR).
func buildCategoryFilter(spec string) string {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return ""
	}
	parts := strings.Split(spec, ",")
	var vals []string
	for _, p := range parts {
		p = strings.ToLower(strings.TrimSpace(p))
		if p != "" {
			vals = append(vals, p)
		}
	}
	if len(vals) == 0 {
		return ""
	}
	return "category:" + strings.Join(vals, ",")
}

func printCategories(apps []types.AppmanIndex) error {
	set := map[string]int{}
	for _, app := range apps {
		for _, c := range app.Categories {
			c = strings.TrimSpace(c)
			if c == "" {
				continue
			}
			set[c]++
		}
	}
	if len(set) == 0 {
		fmt.Printf("%s  No categories found in the catalog.\n", tui.Yellow("ℹ"))
		return nil
	}
	names := make([]string, 0, len(set))
	for n := range set {
		names = append(names, n)
	}
	sort.SliceStable(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})

	tui.Section("Categories", fmt.Sprint(len(names)))
	tbl := tui.NewTable("CATEGORY", "APPS")
	for _, n := range names {
		tbl.AddRow(tui.Cyan(n), fmt.Sprint(set[n]))
	}
	tbl.Render()
	fmt.Println()
	tui.Hint("Filter:", "appman search -c <category>")
	fmt.Println()
	return nil
}

func fetchCatalog(mirror string) ([]types.AppmanIndex, error) {
	return FetchCatalog(mirror)
}

// searchByName performs a non-interactive search by name (kept for backward compatibility)
func searchByName(mirror string, apps []types.AppmanIndex, name string) error {
	return RunSearchByName(mirror, apps, name)
}

// hintClient is shared by the hint lookups so they reuse connections.
var hintClient = httpx.NewClient(2500 * time.Millisecond)

// fetchHint gets version and size for the app card. The catalog and GitHub
// are asked at the same time; the catalog answer wins when both have one.
func fetchHint(mirror string, app types.AppmanIndex) *releaseHint {
	gh := make(chan *releaseHint, 1)
	go func() { gh <- fetchGitHubReleaseHint(app) }()
	if h := fetchReleaseHint(mirror, app.Name); h != nil {
		return h
	}
	return <-gh
}

// fetchReleaseHint tries catalog core.json for latest tag + asset size (details only).
func fetchReleaseHint(mirror, appName string) *releaseHint {
	if mirror == "" || appName == "" {
		return nil
	}
	base := strings.TrimRight(mirror, "/")
	var candidates []string
	for _, c := range []string{appName, strings.ReplaceAll(appName, " ", "_"), strings.ToLower(appName)} {
		if !slices.Contains(candidates, c) {
			candidates = append(candidates, c)
		}
	}
	client := hintClient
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
	// Minimal parse: look for "tag" and "size" near AppImage assets
	// Prefer github.com/buger/jsonparser if available — use encoding/json fallback map
	var root map[string]json.RawMessage
	if err := json.Unmarshal(body, &root); err != nil {
		return nil
	}
	var bestTag, bestSize, bestAsset string
	bestIdx := -1
	for k, v := range root {
		// numeric keys only
		idx := 0
		ok := true
		for _, ch := range k {
			if ch < '0' || ch > '9' {
				ok = false
				break
			}
			idx = idx*10 + int(ch-'0')
		}
		if !ok {
			continue
		}
		var rel struct {
			Tag    string `json:"tag"`
			Assets map[string]struct {
				Name string `json:"name"`
				Size string `json:"size"`
			} `json:"assets"`
		}
		if err := json.Unmarshal(v, &rel); err != nil || rel.Tag == "" {
			continue
		}
		sanitize.Struct(&rel)
		assetName, size := "", ""
		for _, a := range rel.Assets {
			if a.Name == "" {
				continue
			}
			if assetName == "" || strings.Contains(strings.ToLower(a.Name), "appimage") {
				assetName, size = a.Name, a.Size
			}
		}
		if bestIdx < 0 || idx > bestIdx {
			bestIdx = idx
			bestTag, bestSize, bestAsset = rel.Tag, size, assetName
		}
	}
	if bestTag == "" && bestAsset == "" {
		return nil
	}
	return &releaseHint{Version: bestTag, Size: bestSize, Asset: bestAsset}
}

// fetchGitHubReleaseHint uses GitHub API when catalog has a GitHub link.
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
	resp, err := hintClient.Do(req)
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
	var rel struct {
		TagName string `json:"tag_name"`
		Assets  []struct {
			Name string `json:"name"`
			Size int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return nil
	}
	sanitize.Struct(&rel)
	var assetName, sizeStr string
	for _, a := range rel.Assets {
		lower := strings.ToLower(a.Name)
		if !strings.Contains(lower, "appimage") && !strings.HasSuffix(lower, ".appimage") {
			continue
		}
		assetName = a.Name
		if a.Size > 0 {
			sizeStr = formatBytesHint(a.Size)
		}
	}
	if rel.TagName == "" && assetName == "" {
		return nil
	}
	return &releaseHint{Version: rel.TagName, Size: sizeStr, Asset: assetName}
}

func formatBytesHint(b int64) string {
	const kb = 1024
	const mb = 1024 * kb
	const gb = 1024 * mb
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
