// Package catalog provides tests for the resolve functions.
package catalog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestResolve(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Create personal catalog with an app
	personalDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "personal",
		Apps: []Entry{
			{ID: "personal-app", Name: "Personal App", Executable: "personal-app", Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}
	if err := SavePersonal(paths, personalDoc); err != nil {
		t.Fatalf("SavePersonal failed: %v", err)
	}

	// Create remote catalog
	remoteDir := remoteDir(paths, "test-remote")
	if err := ensureDir(remoteDir); err != nil {
		t.Fatalf("ensureDir failed: %v", err)
	}
	remoteDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "Test Remote",
		Apps: []Entry{
			{ID: "remote-app", Name: "Remote App", Executable: "remote-app", Source: Source{Type: "github", Slug: "owner/repo2"}},
		},
	}
	remoteFile := filepath.Join(remoteDir, "catalog.json")
	data, _ := json.MarshalIndent(remoteDoc, "", "  ")
	if err := os.WriteFile(remoteFile, data, 0o644); err != nil {
		t.Fatalf("Failed to write remote catalog: %v", err)
	}

	settings := Settings{
		PersonalEnabled: true,
		Remotes: []RemoteMeta{
			{ID: "test-remote", Name: "Test Remote", Origin: "https://example.com/2.json", Enabled: true},
		},
	}

	// Test resolve personal app (priority 0)
	resolved, ok := Resolve(paths, settings, "personal-app")
	if !ok {
		t.Fatal("Resolve should find personal app")
	}
	if resolved.Entry.ID != "personal-app" {
		t.Errorf("Resolved ID = %q, want %q", resolved.Entry.ID, "personal-app")
	}
	if resolved.Catalog != IDPersonal {
		t.Errorf("Catalog = %q, want %q", resolved.Catalog, IDPersonal)
	}
	if resolved.Priority != 0 {
		t.Errorf("Priority = %d, want 0", resolved.Priority)
	}

	// Test resolve remote app (priority 1)
	resolved, ok = Resolve(paths, settings, "remote-app")
	if !ok {
		t.Fatal("Resolve should find remote app")
	}
	if resolved.Entry.ID != "remote-app" {
		t.Errorf("Resolved ID = %q, want %q", resolved.Entry.ID, "remote-app")
	}
	if resolved.Catalog != "test-remote" {
		t.Errorf("Catalog = %q, want %q", resolved.Catalog, "test-remote")
	}
	if resolved.Priority != 1 {
		t.Errorf("Priority = %d, want 1", resolved.Priority)
	}

	// Test resolve non-existent
	resolved, ok = Resolve(paths, settings, "nonexistent")
	if ok {
		t.Error("Resolve should return false for non-existent")
	}

	// Test resolve with empty name
	resolved, ok = Resolve(paths, settings, "")
	if ok {
		t.Error("Resolve should return false for empty name")
	}

	// Test resolve with personal disabled
	settings.PersonalEnabled = false
	resolved, ok = Resolve(paths, settings, "personal-app")
	if ok {
		t.Error("Resolve should not find personal app when personal disabled")
	}

	// Test resolve with remote disabled
	settings.PersonalEnabled = true
	settings.Remotes[0].Enabled = false
	resolved, ok = Resolve(paths, settings, "remote-app")
	if ok {
		t.Error("Resolve should not find remote app when remote disabled")
	}
}

func TestFindInDoc(t *testing.T) {
	doc := Document{
		Apps: []Entry{
			{ID: "app1", Name: "App One", Executable: "app1"},
			{ID: "app2", Name: "App Two", Executable: "app2"},
			{ID: "app3", Name: "App Three", Executable: "app3"},
		},
	}

	// Test find by ID
	entry, ok := findInDoc(doc, "app1")
	if !ok {
		t.Fatal("findInDoc should find by ID")
	}
	if entry.ID != "app1" {
		t.Errorf("Found ID = %q, want %q", entry.ID, "app1")
	}

	// Test find by Name
	entry, ok = findInDoc(doc, "App Two")
	if !ok {
		t.Fatal("findInDoc should find by Name")
	}
	if entry.ID != "app2" {
		t.Errorf("Found ID = %q, want %q", entry.ID, "app2")
	}

	// Test find by Executable
	entry, ok = findInDoc(doc, "app3")
	if !ok {
		t.Fatal("findInDoc should find by Executable")
	}
	if entry.ID != "app3" {
		t.Errorf("Found ID = %q, want %q", entry.ID, "app3")
	}

	// Test case insensitive
	entry, ok = findInDoc(doc, "APP1")
	if !ok {
		t.Fatal("findInDoc should be case-insensitive")
	}
	entry, ok = findInDoc(doc, "app one")
	if !ok {
		t.Fatal("findInDoc should be case-insensitive for Name")
	}

	// Test not found
	_, ok = findInDoc(doc, "nonexistent")
	if ok {
		t.Error("findInDoc should return false for nonexistent")
	}

	// Test empty name
	_, ok = findInDoc(doc, "")
	if ok {
		t.Error("findInDoc should return false for empty name")
	}
}

func TestCollectSearchEntries(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Create personal catalog
	personalDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "personal",
		Apps: []Entry{
			{ID: "personal-app", Name: "Personal App", Executable: "personal-app", Summary: "Personal", Categories: []string{"cat1"}, Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}
	if err := SavePersonal(paths, personalDoc); err != nil {
		t.Fatalf("SavePersonal failed: %v", err)
	}

	// Create remote catalog
	remoteDir := remoteDir(paths, "test-remote")
	if err := ensureDir(remoteDir); err != nil {
		t.Fatalf("ensureDir failed: %v", err)
	}
	remoteDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "Test Remote",
		Apps: []Entry{
			{ID: "remote-app", Name: "Remote App", Executable: "remote-app", Summary: "Remote", Categories: []string{"cat2"}, Source: Source{Type: "github", Slug: "owner/repo2"}},
		},
	}
	remoteFile := filepath.Join(remoteDir, "catalog.json")
	data, _ := json.MarshalIndent(remoteDoc, "", "  ")
	if err := os.WriteFile(remoteFile, data, 0o644); err != nil {
		t.Fatalf("Failed to write remote catalog: %v", err)
	}

	settings := Settings{
		PersonalEnabled: true,
		Remotes: []RemoteMeta{
			{ID: "test-remote", Name: "Test Remote", Origin: "https://example.com/2.json", Enabled: true},
		},
	}

	entries := CollectSearchEntries(paths, settings)

	if len(entries) != 2 {
		t.Errorf("CollectSearchEntries returned %d entries, want 2", len(entries))
	}

	// Check personal entry
	foundPersonal := false
	for _, e := range entries {
		if e.ID == "personal-app" {
			foundPersonal = true
			if e.Maintainer != "[personal]" {
				t.Errorf("Personal maintainer = %q, want %q", e.Maintainer, "[personal]")
			}
			if e.Name != "Personal App" {
				t.Errorf("Personal name = %q, want %q", e.Name, "Personal App")
			}
			if len(e.Categories) != 1 || e.Categories[0] != "cat1" {
				t.Errorf("Personal categories = %v, want [cat1]", e.Categories)
			}
			if len(e.Links) != 1 || e.Links[0].Type != "GitHub" {
				t.Errorf("Personal links = %v", e.Links)
			}
			break
		}
	}
	if !foundPersonal {
		t.Error("Personal app not found in results")
	}

	// Check remote entry
	foundRemote := false
	for _, e := range entries {
		if e.ID == "remote-app" {
			foundRemote = true
			if e.Maintainer != "[test-remote]" {
				t.Errorf("Remote maintainer = %q, want %q", e.Maintainer, "[test-remote]")
			}
			break
		}
	}
	if !foundRemote {
		t.Error("Remote app not found in results")
	}

	// Test with personal disabled
	settings.PersonalEnabled = false
	entries = CollectSearchEntries(paths, settings)
	if len(entries) != 1 {
		t.Errorf("CollectSearchEntries with personal disabled returned %d entries, want 1", len(entries))
	}

	// Test with remote disabled
	settings.PersonalEnabled = true
	settings.Remotes[0].Enabled = false
	entries = CollectSearchEntries(paths, settings)
	if len(entries) != 1 {
		t.Errorf("CollectSearchEntries with remote disabled returned %d entries, want 1", len(entries))
	}
}

func TestCollectSearchEntriesDeduplication(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Create personal catalog with app
	personalDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "personal",
		Apps: []Entry{
			{ID: "same-app", Name: "Same App", Executable: "same-app", Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}
	if err := SavePersonal(paths, personalDoc); err != nil {
		t.Fatalf("SavePersonal failed: %v", err)
	}

	// Create remote catalog with same app ID
	remoteDir := remoteDir(paths, "test-remote")
	if err := ensureDir(remoteDir); err != nil {
		t.Fatalf("ensureDir failed: %v", err)
	}
	remoteDoc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "Test Remote",
		Apps: []Entry{
			{ID: "same-app", Name: "Same App Remote", Executable: "same-app", Source: Source{Type: "github", Slug: "owner/repo2"}},
		},
	}
	remoteFile := filepath.Join(remoteDir, "catalog.json")
	data, _ := json.MarshalIndent(remoteDoc, "", "  ")
	if err := os.WriteFile(remoteFile, data, 0o644); err != nil {
		t.Fatalf("Failed to write remote catalog: %v", err)
	}

	settings := Settings{
		PersonalEnabled: true,
		Remotes: []RemoteMeta{
			{ID: "test-remote", Name: "Test Remote", Origin: "https://example.com/2.json", Enabled: true},
		},
	}

	entries := CollectSearchEntries(paths, settings)

	// Should deduplicate - personal has priority (0) so it should win
	if len(entries) != 1 {
		t.Errorf("CollectSearchEntries deduplication: expected 1 entry, got %d", len(entries))
	}
	if entries[0].ID != "same-app" {
		t.Errorf("Entry ID = %q, want %q", entries[0].ID, "same-app")
	}
	if entries[0].Maintainer != "[personal]" {
		t.Errorf("Maintainer = %q, want %q (personal should win)", entries[0].Maintainer, "[personal]")
	}
}
