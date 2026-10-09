package catalog

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/go-github/v31/github"
)

// EnrichEntryFromGitHub fills empty fields on entry from the GitHub API (repo + latest release).
// Existing non-empty fields are preserved. Requires entry.Source.Type == "github" and a valid slug.
func EnrichEntryFromGitHub(ctx context.Context, entry *Entry) error {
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

	client := github.NewClient(&http.Client{Timeout: 12 * time.Second})
	r, _, err := client.Repositories.Get(ctx, owner, repo)
	if err != nil {
		return fmt.Errorf("github repo %s: %w", slug, err)
	}

	// Identity
	if entry.ID == "" {
		entry.ID = repo
	}
	if entry.Executable == "" {
		entry.Executable = repo
	}
	if entry.Name == "" {
		if r.GetName() != "" {
			entry.Name = r.GetName()
		} else {
			entry.Name = repo
		}
	}

	// Description
	if entry.Summary == "" && r.GetDescription() != "" {
		entry.Summary = strings.TrimSpace(r.GetDescription())
	}

	// Homepage (prefer repo homepage, else github page)
	if entry.Homepage == "" {
		if hp := strings.TrimSpace(r.GetHomepage()); hp != "" {
			entry.Homepage = hp
		} else if r.GetHTMLURL() != "" {
			entry.Homepage = r.GetHTMLURL()
		}
	}

	// Maintainer from owner
	if entry.Maintainer == "" && r.GetOwner() != nil {
		login := r.GetOwner().GetLogin()
		if login != "" {
			entry.Maintainer = login
		}
	}

	// Categories from topics (+ language as soft hint)
	if len(entry.Categories) == 0 {
		topics, _, terr := client.Repositories.ListAllTopics(ctx, owner, repo)
		if terr == nil && len(topics) > 0 {
			entry.Categories = normalizeTopics(topics)
		}
	}

	// Notes: stars, license, language (informational, only if notes empty)
	if entry.Notes == "" {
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

	// Latest release tag as version hint
	if entry.Version == "" {
		rel, _, rerr := client.Repositories.GetLatestRelease(ctx, owner, repo)
		if rerr == nil && rel != nil && rel.GetTagName() != "" {
			entry.Version = rel.GetTagName()
		}
	}

	entry.Source.Type = "github"
	entry.Source.Slug = owner + "/" + repo
	return nil
}

func normalizeTopics(topics []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(topics))
	for _, t := range topics {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		// title-case light: appimage -> AppImage is special-cased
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
