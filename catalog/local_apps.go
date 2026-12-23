package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"appman/internal/helpers"
)

// IsLocalOrigin reports whether origin is a local path or file:// URI.
func IsLocalOrigin(origin string) bool {
	origin = strings.TrimSpace(origin)
	if origin == "" {
		return false
	}
	if strings.HasPrefix(origin, "file://") {
		return true
	}
	if strings.Contains(origin, "://") {
		return false
	}
	return true
}

// LoadCatalogApps loads apps for personal or a remote id.
func LoadCatalogApps(paths Paths, catalogID string) (Document, error) {
	catalogID = strings.TrimSpace(catalogID)
	if catalogID == "" || catalogID == IDPersonal {
		return LoadPersonal(paths)
	}
	return LoadDocumentFile(filepath.Join(remoteDir(paths, catalogID), "catalog.json"))
}

// SaveCatalogApps saves personal or local-remote catalog apps.
func SaveCatalogApps(paths Paths, settings Settings, catalogID string, doc Document) error {
	catalogID = strings.TrimSpace(catalogID)
	if catalogID == "" || catalogID == IDPersonal {
		return SavePersonal(paths, doc)
	}
	// only allow write for local-origin remotes
	var origin string
	for _, r := range settings.Remotes {
		if r.ID == sanitizeID(catalogID) {
			origin = r.Origin
			break
		}
	}
	if origin == "" {
		return fmt.Errorf("catalog %q not found", catalogID)
	}
	if !IsLocalOrigin(origin) {
		return fmt.Errorf("catalog %q is remote (HTTP/GitHub) — edit the source repo, or import --as-personal", catalogID)
	}
	if err := WriteRemoteCatalogDoc(paths, catalogID, doc); err != nil {
		return err
	}
	// also write back to origin file if path-like
	path := strings.TrimPrefix(origin, "file://")
	if IsLocalOrigin(origin) {
		raw, err := jsonMarshalDoc(doc)
		if err != nil {
			return err
		}
		return writeFile(path, raw)
	}
	return nil
}

func jsonMarshalDoc(doc Document) ([]byte, error) {
	doc.Format = FormatName
	doc.Version = FormatVer
	if doc.UpdatedAt == "" {
		doc.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	return b, nil
}

func writeFile(path string, data []byte) error {
	return helpers.WriteFileAtomic(path, data, 0o644)
}

// CatalogAddApp adds/replaces a GitHub app entry in personal or local remote catalog.
func CatalogAddApp(paths Paths, settings Settings, catalogID, slug, execName string) error {
	slug = strings.TrimSpace(slug)
	if strings.Count(slug, "/") != 1 {
		return fmt.Errorf("slug must be owner/repo")
	}
	if execName == "" {
		execName = strings.Split(slug, "/")[1]
	}
	doc, err := LoadCatalogApps(paths, catalogID)
	if errors.Is(err, os.ErrNotExist) {
		doc = EmptyDocument(catalogID)
	} else if err != nil {
		// Saving an empty document here would erase a catalog with a typo in it.
		return fmt.Errorf("read catalog %s: %w", catalogID, err)
	}
	entry := Entry{
		ID: execName, Name: execName, Executable: execName,
		Source: Source{Type: "github", Slug: slug},
	}
	// Best-effort: fill summary, categories, homepage, version, etc. from GitHub API
	_ = EnrichEntryFromGitHub(context.Background(), &entry)

	found := false
	for i := range doc.Apps {
		if strings.EqualFold(doc.Apps[i].ID, execName) || strings.EqualFold(doc.Apps[i].Executable, execName) {
			doc.Apps[i] = entry
			found = true
			break
		}
	}
	if !found {
		doc.Apps = append(doc.Apps, entry)
	}
	return SaveCatalogApps(paths, settings, catalogID, doc)
}

// CatalogRemoveApp removes an app from personal or local remote catalog.
func CatalogRemoveApp(paths Paths, settings Settings, catalogID, name string) error {
	doc, err := LoadCatalogApps(paths, catalogID)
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
		return fmt.Errorf("%q not found in catalog %s", name, catalogID)
	}
	doc.Apps = out
	return SaveCatalogApps(paths, settings, catalogID, doc)
}

// CatalogEditApp applies a patch to an app in personal or local remote catalog.
func CatalogEditApp(paths Paths, settings Settings, catalogID, name string, patch EntryPatch) error {
	if !patch.HasAny() {
		return fmt.Errorf("nothing to change — set at least one field")
	}
	doc, err := LoadCatalogApps(paths, catalogID)
	if err != nil {
		return err
	}
	for i := range doc.Apps {
		e := &doc.Apps[i]
		if !strings.EqualFold(e.ID, name) && !strings.EqualFold(e.Executable, name) && !strings.EqualFold(e.Name, name) {
			continue
		}
		if err := ApplyEntryPatch(e, patch); err != nil {
			return err
		}
		return SaveCatalogApps(paths, settings, catalogID, doc)
	}
	return fmt.Errorf("%q not found in catalog %s", name, catalogID)
}
