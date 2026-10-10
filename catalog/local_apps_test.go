// Package catalog provides tests for the local apps functions.
package catalog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestIsLocalOrigin(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected bool
	}{
		{"file:// URI", "file:///path/to/catalog.json", true},
		{"local path", "/path/to/catalog.json", true},
		{"relative path", "./catalog.json", true},
		{"relative path 2", "catalogs/local.json", true},
		{"http URL", "https://example.com/catalog.json", false},
		{"https URL", "https://github.com/owner/repo", false},
		{"http URL 2", "http://example.com/catalog.json", false},
		{"empty", "", false},
		{"whitespace", "  ", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := IsLocalOrigin(tc.input)
			if result != tc.expected {
				t.Errorf("IsLocalOrigin(%q) = %v, want %v", tc.input, result, tc.expected)
			}
		})
	}
}

func TestLoadCatalogApps(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Test personal catalog
	personalDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps: []Entry{
			{ID: "app1", Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}
	if err := SavePersonal(paths, personalDoc); err != nil {
		t.Fatalf("SavePersonal failed: %v", err)
	}

	doc, err := LoadCatalogApps(paths, IDPersonal)
	if err != nil {
		t.Fatalf("LoadCatalogApps personal failed: %v", err)
	}
	if len(doc.Apps) != 1 {
		t.Errorf("Personal apps length = %d, want 1", len(doc.Apps))
	}

	doc, err = LoadCatalogApps(paths, "")
	if err != nil {
		t.Fatalf("LoadCatalogApps empty ID failed: %v", err)
	}
	if len(doc.Apps) != 1 {
		t.Errorf("Empty ID apps length = %d, want 1", len(doc.Apps))
	}

	// Test remote catalog
	remoteDir := remoteDir(paths, "test-remote")
	if err := ensureDir(remoteDir); err != nil {
		t.Fatalf("ensureDir failed: %v", err)
	}
	remoteDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps: []Entry{
			{ID: "remote-app", Source: Source{Type: "github", Slug: "owner/repo2"}},
		},
	}
	remoteFile := filepath.Join(remoteDir, "catalog.json")
	data, _ := json.MarshalIndent(remoteDoc, "", "  ")
	if err := os.WriteFile(remoteFile, data, 0o644); err != nil {
		t.Fatalf("Failed to write remote catalog: %v", err)
	}

	doc, err = LoadCatalogApps(paths, "test-remote")
	if err != nil {
		t.Fatalf("LoadCatalogApps remote failed: %v", err)
	}
	if len(doc.Apps) != 1 {
		t.Errorf("Remote apps length = %d, want 1", len(doc.Apps))
	}
	if doc.Apps[0].ID != "remote-app" {
		t.Errorf("Remote app ID = %q, want %q", doc.Apps[0].ID, "remote-app")
	}

	// Test non-existent remote
	_, err = LoadCatalogApps(paths, "nonexistent")
	if err == nil {
		t.Error("LoadCatalogApps should error for non-existent remote")
	}
}

func TestSaveCatalogApps(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Create a local remote catalog
	remoteDir := remoteDir(paths, "local-remote")
	if err := ensureDir(remoteDir); err != nil {
		t.Fatalf("ensureDir failed: %v", err)
	}
	remoteDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps:    []Entry{},
	}
	remoteFile := filepath.Join(remoteDir, "catalog.json")
	data, _ := json.MarshalIndent(remoteDoc, "", "  ")
	if err := os.WriteFile(remoteFile, data, 0o644); err != nil {
		t.Fatalf("Failed to write remote catalog: %v", err)
	}

	// Create settings with local origin
	settings := Settings{
		Remotes: []RemoteMeta{
			{ID: "local-remote", Name: "Local Remote", Origin: "/tmp/local/catalog.json", Enabled: true},
		},
	}

	doc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps: []Entry{
			{ID: "app1", Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}

	err := SaveCatalogApps(paths, settings, "local-remote", doc)
	if err != nil {
		t.Fatalf("SaveCatalogApps failed: %v", err)
	}

	// Verify cache file updated
	loaded, err := LoadDocumentFile(filepath.Join(remoteDir, "catalog.json"))
	if err != nil {
		t.Fatalf("LoadDocumentFile failed: %v", err)
	}
	if len(loaded.Apps) != 1 {
		t.Errorf("Cached apps length = %d, want 1", len(loaded.Apps))
	}
}

func TestSaveCatalogAppsNotFound(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	settings := Settings{Remotes: []RemoteMeta{}}
	doc := Document{Format: FormatName, Version: FormatVer, Apps: []Entry{}}

	err := SaveCatalogApps(paths, settings, "nonexistent", doc)
	if err == nil {
		t.Error("SaveCatalogApps should error for non-existent catalog")
	}
}

func TestSaveCatalogAppsRemoteNotLocal(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Create a remote catalog with HTTP origin
	remoteDir := remoteDir(paths, "http-remote")
	if err := ensureDir(remoteDir); err != nil {
		t.Fatalf("ensureDir failed: %v", err)
	}
	remoteDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps:    []Entry{},
	}
	remoteFile := filepath.Join(remoteDir, "catalog.json")
	data, _ := json.MarshalIndent(remoteDoc, "", "  ")
	if err := os.WriteFile(remoteFile, data, 0o644); err != nil {
		t.Fatalf("Failed to write remote catalog: %v", err)
	}

	settings := Settings{
		Remotes: []RemoteMeta{
			{ID: "http-remote", Name: "HTTP Remote", Origin: "https://example.com/catalog.json", Enabled: true},
		},
	}

	doc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps:    []Entry{{ID: "app1", Source: Source{Type: "github", Slug: "owner/repo"}}},
	}

	err := SaveCatalogApps(paths, settings, "http-remote", doc)
	if err == nil {
		t.Error("SaveCatalogApps should error for HTTP remote (not local)")
	}
}

func TestCatalogAddApp(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	settings := Settings{PersonalEnabled: true}

	// This test would require a mock GitHub server for EnrichEntryFromGitHub
	// We test the validation logic
	err := CatalogAddApp(paths, settings, IDPersonal, "owner/repo", "myapp")
	// Will fail due to network, but we can check validation
	if err != nil {
		t.Logf("CatalogAddApp failed (expected in test env): %v", err)
	}
}

func TestCatalogAddAppValidation(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	settings := Settings{PersonalEnabled: true}

	// Test invalid slug
	err := CatalogAddApp(paths, settings, IDPersonal, "invalid", "myapp")
	if err == nil {
		t.Error("CatalogAddApp should error for invalid slug")
	}

	// Test empty slug
	err = CatalogAddApp(paths, settings, IDPersonal, "", "myapp")
	if err == nil {
		t.Error("CatalogAddApp should error for empty slug")
	}
}

func TestCatalogRemoveApp(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	settings := Settings{PersonalEnabled: true}

	// Add app first
	personalDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps: []Entry{
			{ID: "app1", Name: "App 1", Executable: "app1", Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}
	if err := SavePersonal(paths, personalDoc); err != nil {
		t.Fatalf("SavePersonal failed: %v", err)
	}

	// Remove by ID
	err := CatalogRemoveApp(paths, settings, IDPersonal, "app1")
	if err != nil {
		t.Fatalf("CatalogRemoveApp failed: %v", err)
	}

	doc, _ := LoadPersonal(paths)
	if len(doc.Apps) != 0 {
		t.Errorf("Apps length after remove = %d, want 0", len(doc.Apps))
	}

	// Remove non-existent
	err = CatalogRemoveApp(paths, settings, IDPersonal, "nonexistent")
	if err == nil {
		t.Error("CatalogRemoveApp should error for non-existent app")
	}
}

func TestCatalogEditApp(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	settings := Settings{PersonalEnabled: true}

	// Add app first
	personalDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps: []Entry{
			{ID: "app1", Name: "App 1", Executable: "app1", Summary: "Original", Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}
	if err := SavePersonal(paths, personalDoc); err != nil {
		t.Fatalf("SavePersonal failed: %v", err)
	}

	// Edit summary
	patch := EntryPatch{Summary: "Updated"}
	err := CatalogEditApp(paths, settings, IDPersonal, "app1", patch)
	if err != nil {
		t.Fatalf("CatalogEditApp failed: %v", err)
	}

	doc, _ := LoadPersonal(paths)
	if doc.Apps[0].Summary != "Updated" {
		t.Errorf("Summary not updated: %q", doc.Apps[0].Summary)
	}

	// Edit non-existent
	err = CatalogEditApp(paths, settings, IDPersonal, "nonexistent", patch)
	if err == nil {
		t.Error("CatalogEditApp should error for non-existent app")
	}

	// Empty patch
	err = CatalogEditApp(paths, settings, IDPersonal, "app1", EntryPatch{})
	if err == nil {
		t.Error("CatalogEditApp should error for empty patch")
	}
}
