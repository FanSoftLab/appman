package catalog

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// LoadPersonal reads the personal catalog (empty doc if missing).
func LoadPersonal(paths Paths) (Document, error) {
	data, err := os.ReadFile(paths.PersonalFile)
	if err != nil {
		if os.IsNotExist(err) {
			return EmptyDocument("personal"), nil
		}
		return Document{}, err
	}
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return Document{}, err
	}
	if doc.Apps == nil {
		doc.Apps = []Entry{}
	}
	if doc.Format == "" {
		doc.Format = FormatName
	}
	if doc.Version == 0 {
		doc.Version = FormatVer
	}
	return doc, nil
}

// SavePersonal writes the personal catalog.
func SavePersonal(paths Paths, doc Document) error {
	if err := ensureDir(paths.PersonalDir); err != nil {
		return err
	}
	doc.Format = FormatName
	doc.Version = FormatVer
	if doc.Name == "" {
		doc.Name = "personal"
	}
	doc.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := paths.PersonalFile + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, paths.PersonalFile)
}

// PersonalAdd inserts or replaces an entry by id.
func PersonalAdd(paths Paths, entry Entry) error {
	entry.ID = strings.TrimSpace(entry.ID)
	if entry.ID == "" {
		entry.ID = strings.TrimSpace(entry.Executable)
	}
	if entry.ID == "" {
		return fmt.Errorf("entry id is required")
	}
	// Personal catalog stores GitHub apps only
	if !strings.EqualFold(entry.Source.Type, "github") || strings.TrimSpace(entry.Source.Slug) == "" {
		return fmt.Errorf("personal catalog only accepts GitHub apps (source.type=github with owner/repo slug)")
	}
	if strings.Count(strings.TrimSpace(entry.Source.Slug), "/") != 1 {
		return fmt.Errorf("invalid GitHub slug %q (want owner/repo)", entry.Source.Slug)
	}
	if entry.Executable == "" {
		entry.Executable = entry.ID
	}
	if entry.Name == "" {
		entry.Name = entry.Executable
	}
	doc, err := LoadPersonal(paths)
	if err != nil {
		return err
	}
	found := false
	for i := range doc.Apps {
		if strings.EqualFold(doc.Apps[i].ID, entry.ID) ||
			strings.EqualFold(doc.Apps[i].Executable, entry.Executable) {
			doc.Apps[i] = entry
			found = true
			break
		}
	}
	if !found {
		doc.Apps = append(doc.Apps, entry)
	}
	return SavePersonal(paths, doc)
}

// PersonalRemove deletes by id or executable name.
func PersonalRemove(paths Paths, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("app name is required")
	}
	doc, err := LoadPersonal(paths)
	if err != nil {
		return err
	}
	out := make([]Entry, 0, len(doc.Apps))
	removed := false
	for _, e := range doc.Apps {
		if strings.EqualFold(e.ID, name) || strings.EqualFold(e.Executable, name) || strings.EqualFold(e.Name, name) {
			removed = true
			continue
		}
		out = append(out, e)
	}
	if !removed {
		return fmt.Errorf("%q not found in personal catalog", name)
	}
	doc.Apps = out
	return SavePersonal(paths, doc)
}

// PersonalClear removes all apps from the personal catalog.
func PersonalClear(paths Paths) error {
	doc := EmptyDocument("personal")
	return SavePersonal(paths, doc)
}

// PersonalContains reports whether name is already in personal catalog.
func PersonalContains(paths Paths, name string) bool {
	doc, err := LoadPersonal(paths)
	if err != nil {
		return false
	}
	name = strings.TrimSpace(name)
	for _, e := range doc.Apps {
		if strings.EqualFold(e.ID, name) || strings.EqualFold(e.Executable, name) || strings.EqualFold(e.Name, name) {
			return true
		}
	}
	return false
}


// PersonalEdit updates an existing personal entry (GitHub slug / name / executable).
func PersonalEdit(paths Paths, name, newSlug, newExec string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("app name is required")
	}
	doc, err := LoadPersonal(paths)
	if err != nil {
		return err
	}
	for i := range doc.Apps {
		e := &doc.Apps[i]
		if !strings.EqualFold(e.ID, name) && !strings.EqualFold(e.Executable, name) && !strings.EqualFold(e.Name, name) {
			continue
		}
		if newSlug != "" {
			newSlug = strings.TrimSpace(newSlug)
			if strings.Count(newSlug, "/") != 1 {
				return fmt.Errorf("invalid GitHub slug %q (want owner/repo)", newSlug)
			}
			e.Source = Source{Type: "github", Slug: newSlug}
		}
		if newExec != "" {
			e.Executable = strings.TrimSpace(newExec)
			e.ID = e.Executable
			e.Name = e.Executable
		}
		if e.Source.Type != "github" || e.Source.Slug == "" {
			return fmt.Errorf("personal catalog entries must be GitHub (owner/repo)")
		}
		return SavePersonal(paths, doc)
	}
	return fmt.Errorf("%q not found in personal catalog", name)
}
