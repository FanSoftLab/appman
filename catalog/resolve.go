package catalog

import (
	"fmt"
	"path/filepath"
	"strings"

	"appman/types"
)

// Resolved is a catalog hit ready for install or search display.
type Resolved struct {
	Entry    Entry
	Catalog  string // official | personal | remote-id
	Priority int    // lower = preferred
}

// Resolve finds an app by name/id/executable across enabled catalogs.
// Priority: personal (0) → remotes in order (1..) → not official (caller handles official).
func Resolve(paths Paths, settings Settings, name string) (Resolved, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Resolved{}, false
	}

	if settings.PersonalEnabled {
		doc, err := LoadPersonal(paths)
		if err == nil {
			if e, ok := findInDoc(doc, name); ok {
				return Resolved{Entry: e, Catalog: IDPersonal, Priority: 0}, true
			}
		}
	}

	for i, r := range settings.Remotes {
		if !r.Enabled {
			continue
		}
		doc, err := LoadDocumentFile(filepath.Join(remoteDir(paths, r.ID), "catalog.json"))
		if err != nil {
			continue
		}
		if e, ok := findInDoc(doc, name); ok {
			return Resolved{Entry: e, Catalog: r.ID, Priority: i + 1}, true
		}
	}

	return Resolved{}, false
}

func findInDoc(doc Document, name string) (Entry, bool) {
	for _, e := range doc.Apps {
		if strings.EqualFold(e.ID, name) ||
			strings.EqualFold(e.Executable, name) ||
			strings.EqualFold(e.Name, name) {
			return e, true
		}
	}
	return Entry{}, false
}

// CollectSearchEntries returns AppmanIndex-compatible rows from personal + enabled remotes.
// Catalog tag is stored in Maintainer field as "[catalog:id]" for display (prefix).
func CollectSearchEntries(paths Paths, settings Settings) []types.AppmanIndex {
	var out []types.AppmanIndex
	seen := map[string]bool{}

	add := func(e Entry, catalogID string) {
		key := strings.ToLower(firstNonEmpty(e.ID, e.Executable, e.Name))
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, EntryToAppmanIndex(e, catalogID))
	}

	if settings.PersonalEnabled {
		if doc, err := LoadPersonal(paths); err == nil {
			for _, e := range doc.Apps {
				add(e, IDPersonal)
			}
		}
	}
	for _, r := range settings.Remotes {
		if !r.Enabled {
			continue
		}
		doc, err := LoadDocumentFile(filepath.Join(remoteDir(paths, r.ID), "catalog.json"))
		if err != nil {
			continue
		}
		for _, e := range doc.Apps {
			add(e, r.ID)
		}
	}
	return out
}

// EntryToAppmanIndex maps a catalog entry for the search UI.
func EntryToAppmanIndex(e Entry, catalogID string) types.AppmanIndex {
	name := firstNonEmpty(e.Name, e.Executable, e.ID)
	id := firstNonEmpty(e.ID, e.Executable, name)
	summary := e.Summary
	if summary == "" {
		summary = fmt.Sprintf("from catalog %s", catalogID)
	}
	links := []types.AppmanSource{}
	switch strings.ToLower(e.Source.Type) {
	case "github":
		if e.Source.Slug != "" {
			links = append(links, types.AppmanSource{
				Type: "GitHub",
				URL:  "https://github.com/" + e.Source.Slug,
			})
		}
	case "url":
		if e.Source.URL != "" {
			links = append(links, types.AppmanSource{Type: "Download", URL: e.Source.URL})
		}
	}
	return types.AppmanIndex{
		ID:         id,
		Name:       name,
		Summary:    summary,
		Categories: e.Categories,
		Maintainer: "[" + catalogID + "]",
		Links:      links,
	}
}

// ApplyToInstallOptions sets InstallOptions fields from a resolved catalog entry.
func ApplyToInstallOptions(e Entry, opts *struct {
	Name, From, Executable string
	FromGithub             bool
}) {
	// used via explicit fields in fetchAsset instead
}

// InstallHints from entry for fetchAsset.
type InstallHints struct {
	Name       string
	Executable string
	From       string
	FromGithub bool
	Version    string
	SHA256     string
}

// ToInstallHints converts entry to install routing.
func ToInstallHints(e Entry) InstallHints {
	h := InstallHints{
		Name:       firstNonEmpty(e.Executable, e.ID, e.Name),
		Executable: firstNonEmpty(e.Executable, e.ID, e.Name),
		Version:    e.Version,
		SHA256:     e.Source.SHA256,
	}
	switch strings.ToLower(e.Source.Type) {
	case "github":
		h.FromGithub = true
		h.From = e.Source.Slug
	case "url":
		h.From = e.Source.URL
		h.FromGithub = false
	case "catalog":
		// install by official catalog name
		h.From = ""
		h.FromGithub = false
		h.Name = firstNonEmpty(e.Source.Slug, h.Name)
	default:
		if e.Source.Slug != "" && strings.Count(e.Source.Slug, "/") == 1 {
			h.FromGithub = true
			h.From = e.Source.Slug
		} else if e.Source.URL != "" {
			h.From = e.Source.URL
		}
	}
	return h
}
