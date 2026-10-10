// Package catalog provides tests for the count functions.
package catalog

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCountOfficialApps(t *testing.T) {
	// Test successful count
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/index.min.json" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			// Array of 3 apps
			w.Write([]byte(`[{"id":"app1"},{"id":"app2"},{"id":"app3"}]`))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	count := CountOfficialApps(server.URL)
	if count != 3 {
		t.Errorf("CountOfficialApps = %d, want 3", count)
	}

	// Test with object containing apps key
	server2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/index.min.json" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"apps":[{"id":"app1"},{"id":"app2"}]}`))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server2.Close()

	count = CountOfficialApps(server2.URL)
	if count != 2 {
		t.Errorf("CountOfficialApps with apps key = %d, want 2", count)
	}
}

func TestCountOfficialAppsError(t *testing.T) {
	// Test 404
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	count := CountOfficialApps(server.URL)
	if count != -1 {
		t.Errorf("CountOfficialApps on 404 = %d, want -1", count)
	}

	// Test invalid JSON
	server2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`not valid json`))
	}))
	defer server2.Close()

	count = CountOfficialApps(server2.URL)
	if count != -1 {
		t.Errorf("CountOfficialApps on invalid JSON = %d, want -1", count)
	}

	// Test empty mirror root
	count = CountOfficialApps("")
	if count != -1 {
		t.Errorf("CountOfficialApps with empty mirrorRoot = %d, want -1", count)
	}

	// Test with trailing slash
	server3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/mirror/index.min.json" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`[{"id":"app1"}]`))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server3.Close()

	count = CountOfficialApps(server3.URL + "/mirror/")
	if count != 1 {
		t.Errorf("CountOfficialApps with trailing slash = %d, want 1", count)
	}
}

func TestCountDocumentFile(t *testing.T) {
	tempDir := t.TempDir()

	// Test existing file
	doc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps: []Entry{
			{ID: "app1", Source: Source{Type: "github", Slug: "owner/repo1"}},
			{ID: "app2", Source: Source{Type: "github", Slug: "owner/repo2"}},
			{ID: "app3", Source: Source{Type: "github", Slug: "owner/repo3"}},
		},
	}
	filePath := filepath.Join(tempDir, "catalog.json")
	data, _ := json.MarshalIndent(doc, "", "  ")
	if err := os.WriteFile(filePath, data, 0o644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	count := CountDocumentFile(filePath)
	if count != 3 {
		t.Errorf("CountDocumentFile = %d, want 3", count)
	}

	// Test non-existent file
	count = CountDocumentFile("/nonexistent/catalog.json")
	if count != -1 {
		t.Errorf("CountDocumentFile on non-existent = %d, want -1", count)
	}

	// Test invalid JSON
	invalidPath := filepath.Join(tempDir, "invalid.json")
	if err := os.WriteFile(invalidPath, []byte(`not valid json`), 0o644); err != nil {
		t.Fatalf("Failed to write invalid file: %v", err)
	}
	count = CountDocumentFile(invalidPath)
	if count != -1 {
		t.Errorf("CountDocumentFile on invalid JSON = %d, want -1", count)
	}
}

func TestEnsurePersonalExists(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// First call - should create
	err := EnsurePersonalExists(paths)
	if err != nil {
		t.Fatalf("EnsurePersonalExists failed: %v", err)
	}

	// File should exist
	if _, err := os.Stat(paths.PersonalFile); os.IsNotExist(err) {
		t.Error("Personal file should be created")
	}

	// Second call - should not error
	err = EnsurePersonalExists(paths)
	if err != nil {
		t.Fatalf("EnsurePersonalExists second call failed: %v", err)
	}
}

func TestLocalCatalogAppCount(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Empty personal catalog
	count, err := LocalCatalogAppCount(paths)
	if err != nil {
		t.Fatalf("LocalCatalogAppCount failed: %v", err)
	}
	if count != 0 {
		t.Errorf("LocalCatalogAppCount empty = %d, want 0", count)
	}

	// Add apps
	doc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps: []Entry{
			{ID: "app1", Source: Source{Type: "github", Slug: "owner/repo1"}},
			{ID: "app2", Source: Source{Type: "github", Slug: "owner/repo2"}},
		},
	}
	if err := SavePersonal(paths, doc); err != nil {
		t.Fatalf("SavePersonal failed: %v", err)
	}

	count, err = LocalCatalogAppCount(paths)
	if err != nil {
		t.Fatalf("LocalCatalogAppCount failed: %v", err)
	}
	if count != 2 {
		t.Errorf("LocalCatalogAppCount = %d, want 2", count)
	}
}

func TestWriteRemoteCatalogDoc(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	doc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "Test Remote",
		Apps: []Entry{
			{ID: "app1", Name: "App 1", Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}

	err := WriteRemoteCatalogDoc(paths, "test-remote", doc)
	if err != nil {
		t.Fatalf("WriteRemoteCatalogDoc failed: %v", err)
	}

	// Verify file exists
	remoteDir := remoteDir(paths, "test-remote")
	catalogFile := filepath.Join(remoteDir, "catalog.json")
	if _, err := os.Stat(catalogFile); os.IsNotExist(err) {
		t.Error("Remote catalog file not created")
	}

	// Verify content
	loaded, err := LoadDocumentFile(catalogFile)
	if err != nil {
		t.Fatalf("LoadDocumentFile failed: %v", err)
	}
	if loaded.Name != "Test Remote" {
		t.Errorf("Name = %q, want %q", loaded.Name, "Test Remote")
	}
	if len(loaded.Apps) != 1 {
		t.Errorf("Apps length = %d, want 1", len(loaded.Apps))
	}
	if loaded.Format != FormatName {
		t.Errorf("Format = %q, want %q", loaded.Format, FormatName)
	}
	if loaded.Version != FormatVer {
		t.Errorf("Version = %d, want %d", loaded.Version, FormatVer)
	}
}

func TestWriteRemoteCatalogDocSanitizesID(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	doc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps:    []Entry{},
	}

	err := WriteRemoteCatalogDoc(paths, "Test Remote!", doc)
	if err != nil {
		t.Fatalf("WriteRemoteCatalogDoc failed: %v", err)
	}

	// ID should be sanitized
	remoteDir := remoteDir(paths, "Test Remote!")
	if _, err := os.Stat(remoteDir); os.IsNotExist(err) {
		t.Error("Remote directory should be created with sanitized ID")
	}
}
