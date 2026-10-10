// Package catalog provides tests for the remote catalog functions.
package catalog

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFetchDocumentHTTP(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		doc := Document{
			Format:  FormatName,
			Version: FormatVer,
			Name:    "Test Catalog",
			Apps: []Entry{
				{ID: "app1", Name: "App 1", Source: Source{Type: "github", Slug: "owner/repo1"}},
				{ID: "app2", Name: "App 2", Source: Source{Type: "github", Slug: "owner/repo2"}},
			},
		}
		json.NewEncoder(w).Encode(doc)
	}))
	defer server.Close()

	doc, err := FetchDocument(server.URL)
	if err != nil {
		t.Fatalf("FetchDocument failed: %v", err)
	}

	if doc.Name != "Test Catalog" {
		t.Errorf("Name = %q, want %q", doc.Name, "Test Catalog")
	}
	if len(doc.Apps) != 2 {
		t.Errorf("Apps length = %d, want 2", len(doc.Apps))
	}
	if doc.Apps[0].ID != "app1" {
		t.Errorf("First app ID = %q, want %q", doc.Apps[0].ID, "app1")
	}
}

func TestFetchDocumentHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, err := FetchDocument(server.URL)
	if err == nil {
		t.Error("FetchDocument should error for 404")
	}
}

func TestFetchDocumentFile(t *testing.T) {
	tempDir := t.TempDir()

	// Create a test catalog file
	doc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "File Catalog",
		Apps: []Entry{
			{ID: "app1", Name: "App 1", Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}
	filePath := filepath.Join(tempDir, "catalog.json")
	data, _ := json.MarshalIndent(doc, "", "  ")
	if err := os.WriteFile(filePath, data, 0o644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Test file:// URL
	fetched, err := FetchDocument("file://" + filePath)
	if err != nil {
		t.Fatalf("FetchDocument file:// failed: %v", err)
	}
	if fetched.Name != "File Catalog" {
		t.Errorf("Name = %q, want %q", fetched.Name, "File Catalog")
	}

	// Test local path
	fetched, err = FetchDocument(filePath)
	if err != nil {
		t.Fatalf("FetchDocument local path failed: %v", err)
	}
	if fetched.Name != "File Catalog" {
		t.Errorf("Name = %q, want %q", fetched.Name, "File Catalog")
	}
}

func TestFetchDocumentFileNotFound(t *testing.T) {
	_, err := FetchDocument("/nonexistent/path/catalog.json")
	if err == nil {
		t.Error("FetchDocument should error for non-existent file")
	}
}

func TestFetchDocumentInvalidJSON(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "invalid.json")
	if err := os.WriteFile(filePath, []byte("not valid json"), 0o644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	_, err := FetchDocument(filePath)
	if err == nil {
		t.Error("FetchDocument should error for invalid JSON")
	}
}

func TestFetchDocumentEmptyApps(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		doc := Document{
			Format:  FormatName,
			Version: FormatVer,
			Name:    "Empty Catalog",
			Apps:    nil, // nil apps
		}
		json.NewEncoder(w).Encode(doc)
	}))
	defer server.Close()

	doc, err := FetchDocument(server.URL)
	if err != nil {
		t.Fatalf("FetchDocument failed: %v", err)
	}

	if doc.Apps == nil {
		t.Error("Apps should be initialized to empty slice, not nil")
	}
	if len(doc.Apps) != 0 {
		t.Error("Apps should be empty")
	}
}

func TestAddRemote(t *testing.T) {
	tempDir := t.TempDir()
	paths, err := ResolvePaths(tempDir)
	if err != nil {
		t.Fatalf("ResolvePaths failed: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		doc := Document{
			Format:  FormatName,
			Version: FormatVer,
			Name:    "Test Remote",
			Apps: []Entry{
				{ID: "app1", Name: "App 1", Source: Source{Type: "github", Slug: "owner/repo1"}},
			},
		}
		json.NewEncoder(w).Encode(doc)
	}))
	defer server.Close()

	meta, err := AddRemote(paths, server.URL, "My Remote", true)
	if err != nil {
		t.Fatalf("AddRemote failed: %v", err)
	}

	if meta.ID != "my-remote" {
		t.Errorf("ID = %q, want %q", meta.ID, "my-remote")
	}
	if meta.Name != "My Remote" {
		t.Errorf("Name = %q, want %q", meta.Name, "My Remote")
	}
	if !meta.Enabled {
		t.Error("Enabled should be true")
	}
	if meta.Origin != server.URL {
		t.Errorf("Origin = %q, want %q", meta.Origin, server.URL)
	}

	// Verify cache files created
	cacheDir := remoteDir(paths, meta.ID)
	catalogFile := filepath.Join(cacheDir, "catalog.json")
	metaFile := filepath.Join(cacheDir, "meta.json")

	if _, err := os.Stat(catalogFile); os.IsNotExist(err) {
		t.Error("catalog.json not created in cache")
	}
	if _, err := os.Stat(metaFile); os.IsNotExist(err) {
		t.Error("meta.json not created in cache")
	}

	// Verify settings updated
	settings, err := LoadSettings(paths)
	if err != nil {
		t.Fatalf("LoadSettings failed: %v", err)
	}
	if len(settings.Remotes) != 1 {
		t.Errorf("Settings remotes length = %d, want 1", len(settings.Remotes))
	}
	if settings.Remotes[0].ID != meta.ID {
		t.Errorf("Settings remote ID = %q, want %q", settings.Remotes[0].ID, meta.ID)
	}
}

func TestAddRemoteEmptyOrigin(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	_, err := AddRemote(paths, "", "Test", true)
	if err == nil {
		t.Error("AddRemote should error for empty origin")
	}
}

func TestAddRemoteUsesDocNameWhenNameEmpty(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		doc := Document{
			Format:  FormatName,
			Version: FormatVer,
			Name:    "Doc Name",
			Apps:    []Entry{},
		}
		json.NewEncoder(w).Encode(doc)
	}))
	defer server.Close()

	meta, err := AddRemote(paths, server.URL, "", true)
	if err != nil {
		t.Fatalf("AddRemote failed: %v", err)
	}

	if meta.Name != "Doc Name" {
		t.Errorf("Name = %q, want %q", meta.Name, "Doc Name")
	}
}

func TestRemoveRemote(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Document{
			Format: FormatName, Version: FormatVer, Name: "Test",
			Apps: []Entry{{ID: "app1", Source: Source{Type: "github", Slug: "owner/repo"}}},
		})
	}))
	defer server.Close()

	meta, err := AddRemote(paths, server.URL, "Test Remote", true)
	if err != nil {
		t.Fatalf("AddRemote failed: %v", err)
	}

	// Verify it exists
	settings, _ := LoadSettings(paths)
	if len(settings.Remotes) != 1 {
		t.Fatal("Expected 1 remote after add")
	}

	// Remove it
	err = RemoveRemote(paths, meta.ID)
	if err != nil {
		t.Fatalf("RemoveRemote failed: %v", err)
	}

	// Verify removed from settings
	settings, _ = LoadSettings(paths)
	if len(settings.Remotes) != 0 {
		t.Errorf("Expected 0 remotes after remove, got %d", len(settings.Remotes))
	}

	// Verify cache directory removed
	cacheDir := remoteDir(paths, meta.ID)
	if _, err := os.Stat(cacheDir); !os.IsNotExist(err) {
		t.Error("Cache directory should be removed")
	}
}

func TestRemoveRemoteNotFound(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	err := RemoveRemote(paths, "nonexistent")
	if err == nil {
		t.Error("RemoveRemote should error for non-existent remote")
	}
}

func TestUpdateRemote(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		doc := Document{
			Format:  FormatName,
			Version: FormatVer,
			Name:    "Updated Remote",
			Apps: []Entry{
				{ID: "app1", Name: "App 1", Source: Source{Type: "github", Slug: "owner/repo1"}},
			},
		}
		json.NewEncoder(w).Encode(doc)
	}))
	defer server.Close()

	meta, err := AddRemote(paths, server.URL, "Test Remote", true)
	if err != nil {
		t.Fatalf("AddRemote failed: %v", err)
	}

	// Update
	err = UpdateRemote(paths, meta.ID)
	if err != nil {
		t.Fatalf("UpdateRemote failed: %v", err)
	}

	// Should have called server twice (once for add, once for update)
	if callCount != 2 {
		t.Errorf("Expected 2 server calls, got %d", callCount)
	}

	// Verify updated
	settings, _ := LoadSettings(paths)
	for _, r := range settings.Remotes {
		if r.ID == meta.ID {
			if r.Name != "Updated Remote" {
				t.Errorf("Remote name not updated: %q", r.Name)
			}
			break
		}
	}
}

func TestUpdateRemoteNotFound(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	err := UpdateRemote(paths, "nonexistent")
	if err == nil {
		t.Error("UpdateRemote should error for non-existent remote")
	}
}

func TestImportIntoPersonal(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		doc := Document{
			Format:  FormatName,
			Version: FormatVer,
			Name:    "Source Catalog",
			Apps: []Entry{
				{ID: "app1", Name: "App 1", Executable: "app1", Source: Source{Type: "github", Slug: "owner/repo1"}},
				{ID: "app2", Name: "App 2", Executable: "app2", Source: Source{Type: "github", Slug: "owner/repo2"}},
				{ID: "app3", Name: "App 3", Executable: "app3", Source: Source{Type: "github", Slug: "owner/repo3"}},
			},
		}
		json.NewEncoder(w).Encode(doc)
	}))
	defer server.Close()

	// First import - should add all 3
	added, skipped, err := ImportIntoPersonal(paths, server.URL, false)
	if err != nil {
		t.Fatalf("ImportIntoPersonal failed: %v", err)
	}
	if added != 3 {
		t.Errorf("Added = %d, want 3", added)
	}
	if skipped != 0 {
		t.Errorf("Skipped = %d, want 0", skipped)
	}

	// Second import without overwrite - should skip all
	added, skipped, err = ImportIntoPersonal(paths, server.URL, false)
	if err != nil {
		t.Fatalf("ImportIntoPersonal failed: %v", err)
	}
	if added != 0 {
		t.Errorf("Added = %d, want 0", added)
	}
	if skipped != 3 {
		t.Errorf("Skipped = %d, want 3", skipped)
	}

	// Third import with overwrite - should replace all
	added, skipped, err = ImportIntoPersonal(paths, server.URL, true)
	if err != nil {
		t.Fatalf("ImportIntoPersonal failed: %v", err)
	}
	if added != 3 {
		t.Errorf("Added = %d, want 3 (with overwrite)", added)
	}
	if skipped != 0 {
		t.Errorf("Skipped = %d, want 0 (with overwrite)", skipped)
	}

	// Verify personal catalog has the apps
	personal, err := LoadPersonal(paths)
	if err != nil {
		t.Fatalf("LoadPersonal failed: %v", err)
	}
	if len(personal.Apps) != 3 {
		t.Errorf("Personal apps length = %d, want 3", len(personal.Apps))
	}
}

func TestImportIntoPersonalWithEmptyID(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		doc := Document{
			Format:  FormatName,
			Version: FormatVer,
			Name:    "Source",
			Apps: []Entry{
				{ID: "", Name: "App", Executable: "app", Source: Source{Type: "github", Slug: "owner/repo"}},
			},
		}
		json.NewEncoder(w).Encode(doc)
	}))
	defer server.Close()

	added, skipped, err := ImportIntoPersonal(paths, server.URL, false)
	if err != nil {
		t.Fatalf("ImportIntoPersonal failed: %v", err)
	}
	if added != 1 {
		t.Errorf("Added = %d, want 1", added)
	}
	if skipped != 0 {
		t.Errorf("Skipped = %d, want 0", skipped)
	}
}

func TestLoadDocumentFile(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "catalog.json")

	doc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "Test",
		Apps: []Entry{
			{ID: "app1", Name: "App 1", Source: Source{Type: "github", Slug: "owner/repo"}},
		},
	}
	data, _ := json.MarshalIndent(doc, "", "  ")
	if err := os.WriteFile(filePath, data, 0o644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	loaded, err := LoadDocumentFile(filePath)
	if err != nil {
		t.Fatalf("LoadDocumentFile failed: %v", err)
	}

	if loaded.Name != "Test" {
		t.Errorf("Name = %q, want %q", loaded.Name, "Test")
	}
	if len(loaded.Apps) != 1 {
		t.Errorf("Apps length = %d, want 1", len(loaded.Apps))
	}
}

func TestLoadDocumentFileNotFound(t *testing.T) {
	_, err := LoadDocumentFile("/nonexistent/catalog.json")
	if err == nil {
		t.Error("LoadDocumentFile should error for non-existent file")
	}
}

func TestRemoteDir(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	dir := remoteDir(paths, "test-remote")
	expected := filepath.Join(paths.RemoteRoot, "test-remote")
	if dir != expected {
		t.Errorf("remoteDir = %q, want %q", dir, expected)
	}

	// Test with ID sanitization
	dir = remoteDir(paths, "Test Remote!")
	expected = filepath.Join(paths.RemoteRoot, "test_remote_")
	if dir != expected {
		t.Errorf("remoteDir with special chars = %q, want %q", dir, expected)
	}
}

func TestEnsureDir(t *testing.T) {
	tempDir := t.TempDir()
	dir := filepath.Join(tempDir, "sub", "dir")

	err := ensureDir(dir)
	if err != nil {
		t.Fatalf("ensureDir failed: %v", err)
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("Directory not created: %v", err)
	}
	if !info.IsDir() {
		t.Error("Path is not a directory")
	}
	if info.Mode().Perm() != 0o750 {
		t.Errorf("Directory permissions = %o, want 0750", info.Mode().Perm())
	}
}
