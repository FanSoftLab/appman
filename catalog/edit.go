package catalog

import (
	"fmt"
	"strings"
)

// EntryPatch holds optional field updates for a catalog entry.
// Pointer/sentinel style: empty string means "leave unchanged" except where Clear* is set.
type EntryPatch struct {
	Slug       string // owner/repo
	Executable string
	Name       string // display name (does not change id/executable unless Executable set)
	Summary    string // description
	Categories string // comma-separated list; replaces existing when non-empty
	Homepage   string
	Maintainer string
	Notes      string
	Version    string
	URL        string // direct URL source (sets source.type=url)

	// Clear flags for optional text fields
	ClearSummary    bool
	ClearCategories bool
	ClearHomepage   bool
	ClearMaintainer bool
	ClearNotes      bool
	ClearVersion    bool
}

// HasAny returns true if the patch requests at least one change.
func (p EntryPatch) HasAny() bool {
	return p.Slug != "" || p.Executable != "" || p.Name != "" || p.Summary != "" ||
		p.Categories != "" || p.Homepage != "" || p.Maintainer != "" || p.Notes != "" ||
		p.Version != "" || p.URL != "" ||
		p.ClearSummary || p.ClearCategories || p.ClearHomepage || p.ClearMaintainer ||
		p.ClearNotes || p.ClearVersion
}

// ApplyEntryPatch mutates entry in place.
func ApplyEntryPatch(e *Entry, p EntryPatch) error {
	if e == nil {
		return fmt.Errorf("nil entry")
	}
	if p.Slug != "" {
		slug := strings.TrimSpace(p.Slug)
		if strings.Count(slug, "/") != 1 {
			return fmt.Errorf("invalid GitHub slug %q (want owner/repo)", slug)
		}
		e.Source = Source{Type: "github", Slug: slug}
	}
	if p.URL != "" {
		e.Source = Source{Type: "url", URL: strings.TrimSpace(p.URL)}
	}
	if p.Executable != "" {
		ex := strings.TrimSpace(p.Executable)
		e.Executable = ex
		e.ID = ex
		if p.Name == "" {
			e.Name = ex
		}
	}
	if p.Name != "" {
		e.Name = strings.TrimSpace(p.Name)
	}
	if p.ClearSummary {
		e.Summary = ""
	} else if p.Summary != "" {
		e.Summary = strings.TrimSpace(p.Summary)
	}
	if p.ClearCategories {
		e.Categories = nil
	} else if p.Categories != "" {
		e.Categories = splitCSV(p.Categories)
	}
	if p.ClearHomepage {
		e.Homepage = ""
	} else if p.Homepage != "" {
		e.Homepage = strings.TrimSpace(p.Homepage)
	}
	if p.ClearMaintainer {
		e.Maintainer = ""
	} else if p.Maintainer != "" {
		e.Maintainer = strings.TrimSpace(p.Maintainer)
	}
	if p.ClearNotes {
		e.Notes = ""
	} else if p.Notes != "" {
		e.Notes = strings.TrimSpace(p.Notes)
	}
	if p.ClearVersion {
		e.Version = ""
	} else if p.Version != "" {
		e.Version = strings.TrimSpace(p.Version)
	}
	// Personal catalog still prefers github, but allow url if explicitly set
	if e.Source.Type == "" && e.Source.Slug == "" && e.Source.URL == "" {
		return fmt.Errorf("entry must have a source (github slug or url)")
	}
	return nil
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// FormatEntryDetail returns multi-line human-readable entry info.
func FormatEntryDetail(e Entry) string {
	var b strings.Builder
	name := firstNonEmpty(e.Name, e.Executable, e.ID)
	b.WriteString(name)
	b.WriteString("\n")
	if e.Executable != "" && e.Executable != name {
		b.WriteString("  executable:  " + e.Executable + "\n")
	}
	b.WriteString("  id:          " + e.ID + "\n")
	switch {
	case e.Source.Type == "github" && e.Source.Slug != "":
		b.WriteString("  source:      github:" + e.Source.Slug + "\n")
	case e.Source.URL != "":
		b.WriteString("  source:      url:" + e.Source.URL + "\n")
	default:
		b.WriteString("  source:      " + e.Source.Type + "\n")
	}
	if e.Version != "" {
		b.WriteString("  version:     " + e.Version + "\n")
	}
	if e.Summary != "" {
		b.WriteString("  summary:     " + e.Summary + "\n")
	}
	if len(e.Categories) > 0 {
		b.WriteString("  categories:  " + strings.Join(e.Categories, ", ") + "\n")
	}
	if e.Homepage != "" {
		b.WriteString("  homepage:    " + e.Homepage + "\n")
	}
	if e.Maintainer != "" {
		b.WriteString("  maintainer:  " + e.Maintainer + "\n")
	}
	if e.Notes != "" {
		b.WriteString("  notes:       " + e.Notes + "\n")
	}
	return b.String()
}
