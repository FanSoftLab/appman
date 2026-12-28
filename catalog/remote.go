package catalog

import (
	"appman/internal/helpers"
	"appman/internal/httpx"
	"appman/internal/sanitize"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func sanitizeID(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := b.String()
	if out == "" {
		out = "catalog"
	}
	return out
}

// NormalizeOrigin turns github.com/user/repo into raw catalog.json URL when possible.
func NormalizeOrigin(origin string) string {
	origin = strings.TrimSpace(origin)
	if origin == "" {
		return origin
	}
	// already raw or file
	if strings.HasPrefix(origin, "file://") || strings.HasSuffix(origin, ".json") {
		return origin
	}
	// https://github.com/user/repo[/tree/branch]
	u := strings.TrimSuffix(origin, "/")
	if strings.Contains(u, "github.com/") {
		u = strings.TrimPrefix(u, "https://")
		u = strings.TrimPrefix(u, "http://")
		parts := strings.Split(u, "/")
		// github.com / owner / repo
		if len(parts) >= 3 && parts[0] == "github.com" {
			owner, repo := parts[1], parts[2]
			branch := "main"
			if len(parts) >= 5 && (parts[3] == "tree" || parts[3] == "blob") {
				branch = parts[4]
			}
			return fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/catalog.json", owner, repo, branch)
		}
	}
	return origin
}

// FetchDocument loads catalog JSON from URL or local path.
func FetchDocument(origin string) (Document, error) {
	origin = NormalizeOrigin(origin)
	var data []byte
	var err error

	if strings.HasPrefix(origin, "file://") {
		path := strings.TrimPrefix(origin, "file://")
		data, err = os.ReadFile(path)
	} else if !strings.Contains(origin, "://") {
		// local path
		data, err = os.ReadFile(origin)
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		req, e := http.NewRequestWithContext(ctx, http.MethodGet, origin, nil)
		if e != nil {
			return Document{}, e
		}
		resp, e := httpx.NewClient(0).Do(req)
		if e != nil {
			return Document{}, e
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return Document{}, fmt.Errorf("fetch %s: HTTP %d", origin, resp.StatusCode)
		}
		data, err = httpx.ReadAll(resp.Body, httpx.MaxDocumentSize)
	}
	if err != nil {
		return Document{}, err
	}
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return Document{}, fmt.Errorf("parse catalog: %w", err)
	}
	sanitize.Struct(&doc)
	if doc.Apps == nil {
		doc.Apps = []Entry{}
	}
	return doc, nil
}

// AddRemote fetches origin, stores cache, updates settings.
func AddRemote(paths Paths, origin, name string, enabled bool) (RemoteMeta, error) {
	origin = strings.TrimSpace(origin)
	if origin == "" {
		return RemoteMeta{}, fmt.Errorf("origin URL or path is required")
	}
	doc, err := FetchDocument(origin)
	if err != nil {
		return RemoteMeta{}, err
	}
	id := name
	if id == "" {
		id = doc.Name
	}
	if id == "" {
		id = sanitizeID(origin)
		if len(id) > 40 {
			id = id[:40]
		}
	}
	id = sanitizeID(id)
	if id == IDOfficial || id == IDPersonal {
		// "catalog disable personal" must not become ambiguous.
		id = "remote-" + id
	}

	dir := remoteDir(paths, id)
	if err := ensureDir(dir); err != nil {
		return RemoteMeta{}, err
	}
	// save catalog copy
	raw, _ := json.MarshalIndent(doc, "", "  ")
	raw = append(raw, '\n')
	if err := helpers.WriteFileAtomic(filepath.Join(dir, "catalog.json"), raw, 0o644); err != nil {
		return RemoteMeta{}, err
	}

	meta := RemoteMeta{
		ID:         id,
		Name:       firstNonEmpty(name, doc.Name, id),
		Origin:     NormalizeOrigin(origin),
		Enabled:    enabled,
		ImportedAt: time.Now().UTC().Format(time.RFC3339),
	}
	metaBytes, _ := json.MarshalIndent(meta, "", "  ")
	_ = os.WriteFile(filepath.Join(dir, "meta.json"), append(metaBytes, '\n'), 0o644)

	s, err := LoadSettings(paths)
	if err != nil {
		return meta, err
	}
	// replace if same id
	found := false
	for i := range s.Remotes {
		if s.Remotes[i].ID == id {
			s.Remotes[i] = meta
			found = true
			break
		}
	}
	if !found {
		s.Remotes = append(s.Remotes, meta)
	}
	if err := SaveSettings(paths, s); err != nil {
		return meta, err
	}
	return meta, nil
}

// RemoveRemote drops remote from settings and disk.
func RemoveRemote(paths Paths, id string) error {
	id = sanitizeID(id)
	s, err := LoadSettings(paths)
	if err != nil {
		return err
	}
	out := make([]RemoteMeta, 0, len(s.Remotes))
	found := false
	for _, r := range s.Remotes {
		if r.ID == id {
			found = true
			continue
		}
		out = append(out, r)
	}
	if !found {
		return fmt.Errorf("remote catalog %q not found", id)
	}
	s.Remotes = out
	if err := SaveSettings(paths, s); err != nil {
		return err
	}
	_ = os.RemoveAll(remoteDir(paths, id))
	return nil
}

// UpdateRemote re-fetches a remote catalog.
func UpdateRemote(paths Paths, id string) error {
	id = sanitizeID(id)
	s, err := LoadSettings(paths)
	if err != nil {
		return err
	}
	var meta *RemoteMeta
	for i := range s.Remotes {
		if s.Remotes[i].ID == id {
			meta = &s.Remotes[i]
			break
		}
	}
	if meta == nil {
		return fmt.Errorf("remote catalog %q not found", id)
	}
	doc, err := FetchDocument(meta.Origin)
	if err != nil {
		return err
	}
	dir := remoteDir(paths, id)
	_ = ensureDir(dir)
	raw, _ := json.MarshalIndent(doc, "", "  ")
	if err := helpers.WriteFileAtomic(filepath.Join(dir, "catalog.json"), append(raw, '\n'), 0o644); err != nil {
		return err
	}
	meta.ImportedAt = time.Now().UTC().Format(time.RFC3339)
	if doc.Name != "" {
		meta.Name = doc.Name
	}
	return SaveSettings(paths, s)
}

// ImportIntoPersonal merges apps from origin into personal catalog.
func ImportIntoPersonal(paths Paths, origin string, overwrite bool) (added, skipped int, err error) {
	doc, err := FetchDocument(origin)
	if err != nil {
		return 0, 0, err
	}
	personal, err := LoadPersonal(paths)
	if err != nil {
		return 0, 0, err
	}
	index := map[string]int{}
	for i, e := range personal.Apps {
		index[strings.ToLower(e.ID)] = i
	}
	for _, e := range doc.Apps {
		key := strings.ToLower(strings.TrimSpace(e.ID))
		if key == "" {
			key = strings.ToLower(e.Executable)
		}
		if key == "" {
			skipped++
			continue
		}
		if i, ok := index[key]; ok {
			if overwrite {
				personal.Apps[i] = e
				added++
			} else {
				skipped++
			}
			continue
		}
		personal.Apps = append(personal.Apps, e)
		index[key] = len(personal.Apps) - 1
		added++
	}
	if err := SavePersonal(paths, personal); err != nil {
		return added, skipped, err
	}
	return added, skipped, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// LoadDocumentFile reads a catalog.json from disk.
func LoadDocumentFile(path string) (Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Document{}, err
	}
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return Document{}, err
	}
	sanitize.Struct(&doc)
	if doc.Apps == nil {
		doc.Apps = []Entry{}
	}
	return doc, nil
}
