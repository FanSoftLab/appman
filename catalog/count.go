package catalog

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CountOfficialApps returns the number of apps in the official index.min.json.
// Uses a short HTTP timeout; on failure returns -1, nil (unknown, not fatal).
func CountOfficialApps(mirrorRoot string) int {
	mirrorRoot = strings.TrimRight(strings.TrimSpace(mirrorRoot), "/")
	if mirrorRoot == "" {
		return -1
	}
	url := mirrorRoot + "/index.min.json"
	client := &http.Client{
		Timeout: 20 * time.Second,
		Transport: &http.Transport{
			MaxIdleConnsPerHost: 100,
		},
	}
	resp, err := client.Get(url)
	if err != nil {
		return -1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return -1
	}
	// index is a JSON array of objects
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return -1
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(data, &arr); err != nil {
		// try object with apps key
		var obj struct {
			Apps []json.RawMessage `json:"apps"`
		}
		if err2 := json.Unmarshal(data, &obj); err2 != nil {
			return -1
		}
		return len(obj.Apps)
	}
	return len(arr)
}

// CountDocumentFile returns app count in a catalog.json path.
func CountDocumentFile(path string) int {
	doc, err := LoadDocumentFile(path)
	if err != nil {
		return -1
	}
	return len(doc.Apps)
}

// EnsurePersonalExists creates empty personal catalog if missing.
func EnsurePersonalExists(paths Paths) error {
	if _, err := os.Stat(paths.PersonalFile); err == nil {
		return nil
	}
	return SavePersonal(paths, EmptyDocument("personal"))
}

// LocalCatalogAppCount is a helper for tests/UI.
func LocalCatalogAppCount(paths Paths) (personal int, err error) {
	doc, err := LoadPersonal(paths)
	if err != nil {
		return 0, err
	}
	return len(doc.Apps), nil
}

// WriteRemoteCatalogDoc overwrites remote cache catalog.json (local edit).
func WriteRemoteCatalogDoc(paths Paths, id string, doc Document) error {
	id = sanitizeID(id)
	dir := remoteDir(paths, id)
	if err := ensureDir(dir); err != nil {
		return err
	}
	doc.Format = FormatName
	doc.Version = FormatVer
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "catalog.json"), append(raw, '\n'), 0o644)
}
