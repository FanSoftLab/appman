package catalog

import (
	"context"
	"fmt"
	"strings"
	"time"

	"appman/internal/githubutil"
)

// EnrichOptions controls which fields EnrichEntryFromGitHub overwrites.
type EnrichOptions struct {
	// Force overwrites summary, categories, homepage, maintainer, notes, version
	// even when already set. Identity fields (id/executable) are never replaced
	// when non-empty.
	Force bool
}

// RefreshEvent is emitted for each app during RefreshPersonalFromGitHub.
type RefreshEvent struct {
	Name    string // executable / id
	Slug    string
	Status  string // updated | unchanged | skipped | failed
	Version string
	Summary string
	Error   string
}

// EnrichEntryFromGitHub fills empty fields on entry from the GitHub API (repo + latest release).
// Existing non-empty fields are preserved unless opts.Force is true.
func EnrichEntryFromGitHub(ctx context.Context, entry *Entry) error {
	return EnrichEntryFromGitHubOpts(ctx, entry, EnrichOptions{})
}

// EnrichEntryFromGitHubOpts is the full-control variant.
func EnrichEntryFromGitHubOpts(ctx context.Context, entry *Entry, opts EnrichOptions) error {
	if entry == nil {
		return fmt.Errorf("nil entry")
	}
	slug := strings.TrimSpace(entry.Source.Slug)
	if entry.Source.Type != "github" || slug == "" {
		return fmt.Errorf("entry is not a GitHub source")
	}
	parts := strings.Split(slug, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("invalid GitHub slug %q", slug)
	}
	owner, repo := parts[0], parts[1]

	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	client, err := githubutil.NewClient(12 * time.Second)
	if err != nil {
		return err
	}
	r, _, err := client.Repositories.Get(ctx, owner, repo)
	if err != nil {
		return fmt.Errorf("github repo %s: %w", slug, err)
	}

	if entry.ID == "" {
		entry.ID = repo
	}
	if entry.Executable == "" {
		entry.Executable = repo
	}
	if entry.Name == "" || opts.Force {
		if r.GetName() != "" {
			entry.Name = r.GetName()
		} else if entry.Name == "" {
			entry.Name = repo
		}
	}

	if (entry.Summary == "" || opts.Force) && r.GetDescription() != "" {
		entry.Summary = strings.TrimSpace(r.GetDescription())
	}

	if entry.Homepage == "" || opts.Force {
		if hp := strings.TrimSpace(r.GetHomepage()); hp != "" {
			entry.Homepage = hp
		} else if r.GetHTMLURL() != "" {
			entry.Homepage = r.GetHTMLURL()
		}
	}

	if (entry.Maintainer == "" || opts.Force) && r.GetOwner() != nil {
		if login := r.GetOwner().GetLogin(); login != "" {
			entry.Maintainer = login
		}
	}

	if len(entry.Categories) == 0 || opts.Force {
		topics, _, terr := client.Repositories.ListAllTopics(ctx, owner, repo, nil)
		if terr == nil && len(topics) > 0 {
			entry.Categories = normalizeTopics(topics)
		}
	}

	if entry.Notes == "" || opts.Force {
		var bits []string
		if r.GetLanguage() != "" {
			bits = append(bits, "lang:"+r.GetLanguage())
		}
		if r.License != nil && r.License.GetSPDXID() != "" {
			bits = append(bits, "license:"+r.License.GetSPDXID())
		} else if r.License != nil && r.License.GetName() != "" {
			bits = append(bits, "license:"+r.License.GetName())
		}
		if r.GetStargazersCount() > 0 {
			bits = append(bits, fmt.Sprintf("stars:%d", r.GetStargazersCount()))
		}
		if r.GetArchived() {
			bits = append(bits, "archived")
		}
		if len(bits) > 0 {
			entry.Notes = strings.Join(bits, " · ")
		}
	}

	if entry.Version == "" || opts.Force {
		rel, _, rerr := client.Repositories.GetLatestRelease(ctx, owner, repo)
		if rerr == nil && rel != nil && rel.GetTagName() != "" {
			entry.Version = rel.GetTagName()
		}
	}

	entry.Source.Type = "github"
	entry.Source.Slug = owner + "/" + repo
	return nil
}

// refreshWorkers bounds parallel GitHub lookups.
const refreshWorkers = 6

// RefreshPersonalFromGitHub walks all personal catalog apps and force-enriches
// metadata from GitHub. onEvent is optional and called after each app.
func RefreshPersonalFromGitHub(ctx context.Context, paths Paths, onEvent func(RefreshEvent)) (updated, skipped, failed int, errs []string) {
	doc, err := LoadPersonal(paths)
	if err != nil {
		return 0, 0, 1, []string{err.Error()}
	}

	// Requests run in parallel; results are reported in catalog order.
	type result struct {
		entry Entry
		err   error
	}
	results := make([]chan result, len(doc.Apps))
	slots := make(chan struct{}, refreshWorkers)
	for i := range doc.Apps {
		e := doc.Apps[i]
		if e.Source.Type != "github" || strings.TrimSpace(e.Source.Slug) == "" {
			continue
		}
		ch := make(chan result, 1)
		results[i] = ch
		go func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			err := EnrichEntryFromGitHubOpts(ctx, &e, EnrichOptions{Force: true})
			ch <- result{e, err}
		}()
	}

	changed := false
	for i := range doc.Apps {
		e := &doc.Apps[i]
		name := e.Executable
		if name == "" {
			name = e.Name
		}
		if name == "" {
			name = e.ID
		}
		slug := e.Source.Slug

		if results[i] == nil {
			skipped++
			if onEvent != nil {
				onEvent(RefreshEvent{Name: name, Status: "skipped", Error: "not a GitHub entry"})
			}
			continue
		}
		before := *e
		res := <-results[i]
		if err := res.err; err != nil {
			failed++
			msg := err.Error()
			errs = append(errs, fmt.Sprintf("%s: %v", name, err))
			if onEvent != nil {
				onEvent(RefreshEvent{Name: name, Slug: slug, Status: "failed", Error: msg})
			}
			continue
		}
		*e = res.entry
		if entryMetaChanged(before, *e) {
			updated++
			changed = true
			if onEvent != nil {
				onEvent(RefreshEvent{
					Name: name, Slug: slug, Status: "updated",
					Version: e.Version, Summary: TruncateSummary(e.Summary, 60),
				})
			}
		} else {
			skipped++
			if onEvent != nil {
				onEvent(RefreshEvent{
					Name: name, Slug: slug, Status: "unchanged",
					Version: e.Version, Summary: TruncateSummary(e.Summary, 60),
				})
			}
		}
	}
	if changed {
		if err := SavePersonal(paths, doc); err != nil {
			return updated, skipped, failed + 1, append(errs, err.Error())
		}
	}
	return updated, skipped, failed, errs
}

func entryMetaChanged(a, b Entry) bool {
	if a.Summary != b.Summary || a.Homepage != b.Homepage || a.Maintainer != b.Maintainer ||
		a.Notes != b.Notes || a.Version != b.Version || a.Name != b.Name {
		return true
	}
	if len(a.Categories) != len(b.Categories) {
		return true
	}
	for i := range a.Categories {
		if a.Categories[i] != b.Categories[i] {
			return true
		}
	}
	return false
}

func normalizeTopics(topics []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(topics))
	for _, t := range topics {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		key := strings.ToLower(t)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, t)
		if len(out) >= 12 {
			break
		}
	}
	return out
}

// TruncateSummary returns a single-line summary limited to maxRunes.
func TruncateSummary(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	s = strings.Join(strings.Fields(s), " ")
	if maxRunes <= 0 {
		maxRunes = 72
	}
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	if maxRunes < 3 {
		return string(r[:maxRunes])
	}
	return string(r[:maxRunes-1]) + "…"
}

// FormatPersonalListLine is kept for tests; CLI uses colored layout instead.
func FormatPersonalListLine(e Entry, nameWidth int) string {
	label := e.Executable
	if label == "" {
		label = e.Name
	}
	if label == "" {
		label = e.ID
	}
	src := e.Source.Type
	if e.Source.Slug != "" {
		src = "github:" + e.Source.Slug
	} else if e.Source.URL != "" {
		src = "url:" + e.Source.URL
	}
	ver := e.Version
	if ver == "" {
		ver = "—"
	}
	if nameWidth < 12 {
		nameWidth = 16
	}
	line := fmt.Sprintf("%-*s  %-10s  %s", nameWidth, label, ver, src)
	var b strings.Builder
	b.WriteString(line)
	if sum := TruncateSummary(e.Summary, 72); sum != "" {
		b.WriteString("\n  ")
		b.WriteString(sum)
	}
	if len(e.Categories) > 0 {
		cats := strings.Join(e.Categories, ", ")
		if len([]rune(cats)) > 48 {
			cats = string([]rune(cats)[:47]) + "…"
		}
		b.WriteString("\n  categories: ")
		b.WriteString(cats)
	}
	return b.String()
}
