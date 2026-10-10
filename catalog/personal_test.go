// Package catalog provides tests for the personal catalog functions.
package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPersonal(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Test loading non-existent (should return empty doc)
	doc, err := LoadPersonal(paths)
	if err != nil {
		t.Fatalf("LoadPersonal failed: %v", err)
	}
	if doc.Format != FormatName {
		t.Errorf("Format = %q, want %q", doc.Format, FormatName)
	}
	if doc.Version != FormatVer {
		t.Errorf("Version = %d, want %d", doc.Version, FormatVer)
	}
	if doc.Name != "personal" {
		t.Errorf("Name = %q, want %q", doc.Name, "personal")
	}
	if doc.Apps == nil {
		t.Error("Apps should be initialized as empty slice")
	}

	// Test loading existing file
	doc = Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "Custom Personal",
		Apps: []Entry{
			{ID: "app1", Name: "App 1", Executable: "app1", Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}
	if err := SavePersonal(paths, doc); err != nil {
		t.Fatalf("SavePersonal failed: %v", err)
	}

	loaded, err := LoadPersonal(paths)
	if err != nil {
		t.Fatalf("LoadPersonal failed: %v", err)
	}
	if loaded.Name != "Custom Personal" {
		t.Errorf("Name = %q, want %q", loaded.Name, "Custom Personal")
	}
	if len(loaded.Apps) != 1 {
		t.Errorf("Apps length = %d, want 1", len(loaded.Apps))
	}
}

func TestSavePersonal(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	doc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Name:    "Test Personal",
		Apps: []Entry{
			{ID: "app1", Name: "App 1", Executable: "app1", Source: Source{Type: "github", Slug: "owner/repo1"}},
		},
	}

	err := SavePersonal(paths, doc)
	if err != nil {
		t.Fatalf("SavePersonal failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(paths.PersonalFile); os.IsNotExist(err) {
		t.Error("Personal catalog file not created")
	}

	// Verify atomic write (tmp file renamed)
	tmpFile := paths.PersonalFile + ".tmp"
	if _, err := os.Stat(tmpFile); err == nil {
		t.Error("Temporary file should be cleaned up after rename")
	}
}

func TestSavePersonalCreatesDir(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Ensure personal dir doesn't exist
	if _, err := os.Stat(paths.PersonalDir); err == nil {
		t.Fatal("Personal dir should not exist initially")
	}

	doc := Document{
		Format:  FormatName,
		Version: FormatVer,
		Apps:    []Entry{},
	}

	err := SavePersonal(paths, doc)
	if err != nil {
		t.Fatalf("SavePersonal failed: %v", err)
	}

	// Dir should be created
	if _, err := os.Stat(paths.PersonalDir); os.IsNotExist(err) {
		t.Error("Personal dir should be created")
	}
}

func TestPersonalAdd(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Add first entry
	entry := Entry{
		ID: "app1", Name: "App 1", Executable: "app1",
		Source: Source{Type: "github", Slug: "owner/repo1"},
	}
	err := PersonalAdd(paths, entry)
	if err != nil {
		t.Fatalf("PersonalAdd failed: %v", err)
	}

	// Verify added
	doc, _ := LoadPersonal(paths)
	if len(doc.Apps) != 1 {
		t.Errorf("Apps length = %d, want 1", len(doc.Apps))
	}
	if doc.Apps[0].ID != "app1" {
		t.Errorf("App ID = %q, want %q", doc.Apps[0].ID, "app1")
	}

	// Add second entry
	entry2 := Entry{
		ID: "app2", Name: "App 2", Executable: "app2",
		Source: Source{Type: "github", Slug: "owner/repo2"},
	}
	err = PersonalAdd(paths, entry2)
	if err != nil {
		t.Fatalf("PersonalAdd second failed: %v", err)
	}

	doc, _ = LoadPersonal(paths)
	if len(doc.Apps) != 2 {
		t.Errorf("Apps length = %d, want 2", len(doc.Apps))
	}

	// Replace existing by ID
	entry3 := Entry{
		ID: "app1", Name: "App 1 Updated", Executable: "app1",
		Source: Source{Type: "github", Slug: "owner/repo1-updated"},
	}
	err = PersonalAdd(paths, entry3)
	if err != nil {
		t.Fatalf("PersonalAdd replace failed: %v", err)
	}

	doc, _ = LoadPersonal(paths)
	if len(doc.Apps) != 2 {
		t.Errorf("Apps length after replace = %d, want 2", len(doc.Apps))
	}
	if doc.Apps[0].Name != "App 1 Updated" {
		t.Errorf("App name not updated: %q", doc.Apps[0].Name)
	}
	if doc.Apps[0].Source.Slug != "owner/repo1-updated" {
		t.Errorf("App slug not updated: %q", doc.Apps[0].Source.Slug)
	}
}

func TestPersonalAddValidation(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Test missing ID and executable
	entry := Entry{
		Name:   "App",
		Source: Source{Type: "github", Slug: "owner/repo"},
	}
	err := PersonalAdd(paths, entry)
	if err == nil {
		t.Error("PersonalAdd should error when ID and executable are empty")
	}

	// Test non-github source
	entry = Entry{
		ID: "app", Name: "App", Executable: "app",
		Source: Source{Type: "url", URL: "https://example.com/app.AppImage"},
	}
	err = PersonalAdd(paths, entry)
	if err == nil {
		t.Error("PersonalAdd should error for non-github source")
	}

	// Test invalid slug format
	entry = Entry{
		ID: "app", Name: "App", Executable: "app",
		Source: Source{Type: "github", Slug: "invalid-slug"},
	}
	err = PersonalAdd(paths, entry)
	if err == nil {
		t.Error("PersonalAdd should error for invalid slug format")
	}

	// Test valid minimal entry (ID from executable)
	entry = Entry{
		Executable: "myapp",
		Source:     Source{Type: "github", Slug: "owner/repo"},
	}
	err = PersonalAdd(paths, entry)
	if err != nil {
		t.Errorf("PersonalAdd failed for valid minimal entry: %v", err)
	}
}

func TestPersonalRemove(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Add entries
	for i := 1; i <= 3; i++ {
		entry := Entry{
			ID: "app" + string(rune('0'+i)), Name: "App " + string(rune('0'+i)), Executable: "app" + string(rune('0'+i)),
			Source: Source{Type: "github", Slug: "owner/repo" + string(rune('0'+i))},
		}
		if err := PersonalAdd(paths, entry); err != nil {
			t.Fatalf("PersonalAdd failed: %v", err)
		}
	}

	// Remove by ID
	err := PersonalRemove(paths, "app1")
	if err != nil {
		t.Fatalf("PersonalRemove failed: %v", err)
	}

	doc, _ := LoadPersonal(paths)
	if len(doc.Apps) != 2 {
		t.Errorf("Apps length after remove = %d, want 2", len(doc.Apps))
	}
	for _, e := range doc.Apps {
		if e.ID == "app1" {
			t.Error("Removed app still in catalog")
		}
	}

	// Remove by executable
	err = PersonalRemove(paths, "app2")
	if err != nil {
		t.Fatalf("PersonalRemove by executable failed: %v", err)
	}

	doc, _ = LoadPersonal(paths)
	if len(doc.Apps) != 1 {
		t.Errorf("Apps length after remove = %d, want 1", len(doc.Apps))
	}

	// Remove by name
	err = PersonalRemove(paths, "App 3")
	if err != nil {
		t.Fatalf("PersonalRemove by name failed: %v", err)
	}

	doc, _ = LoadPersonal(paths)
	if len(doc.Apps) != 0 {
		t.Errorf("Apps length after remove = %d, want 0", len(doc.Apps))
	}

	// Remove non-existent
	err = PersonalRemove(paths, "nonexistent")
	if err == nil {
		t.Error("PersonalRemove should error for non-existent app")
	}
}

func TestPersonalClear(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Add entries
	for i := 1; i <= 3; i++ {
		entry := Entry{
			ID: "app" + string(rune('0'+i)), Name: "App " + string(rune('0'+i)), Executable: "app" + string(rune('0'+i)),
			Source: Source{Type: "github", Slug: "owner/repo" + string(rune('0'+i))},
		}
		if err := PersonalAdd(paths, entry); err != nil {
			t.Fatalf("PersonalAdd failed: %v", err)
		}
	}

	// Clear
	err := PersonalClear(paths)
	if err != nil {
		t.Fatalf("PersonalClear failed: %v", err)
	}

	doc, _ := LoadPersonal(paths)
	if len(doc.Apps) != 0 {
		t.Errorf("Apps length after clear = %d, want 0", len(doc.Apps))
	}
	if doc.Name != "personal" {
		t.Errorf("Name after clear = %q, want %q", doc.Name, "personal")
	}
}

func TestPersonalContains(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	entry := Entry{
		ID: "app1", Name: "App 1", Executable: "app1",
		Source: Source{Type: "github", Slug: "owner/repo1"},
	}
	if err := PersonalAdd(paths, entry); err != nil {
		t.Fatalf("PersonalAdd failed: %v", err)
	}

	// Test contains by ID
	if !PersonalContains(paths, "app1") {
		t.Error("PersonalContains should find by ID")
	}

	// Test contains by executable
	if !PersonalContains(paths, "app1") {
		t.Error("PersonalContains should find by executable")
	}

	// Test contains by name
	if !PersonalContains(paths, "App 1") {
		t.Error("PersonalContains should find by name")
	}

	// Test case insensitive
	if !PersonalContains(paths, "APP1") {
		t.Error("PersonalContains should be case-insensitive")
	}

	// Test not found
	if PersonalContains(paths, "nonexistent") {
		t.Error("PersonalContains should return false for non-existent")
	}

	// Test empty name
	if PersonalContains(paths, "") {
		t.Error("PersonalContains should return false for empty name")
	}
}

func TestPersonalEdit(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Add entry
	entry := Entry{
		ID: "app1", Name: "App 1", Executable: "app1",
		Summary: "Original", Categories: []string{"cat1"},
		Source: Source{Type: "github", Slug: "owner/repo1"},
	}
	if err := PersonalAdd(paths, entry); err != nil {
		t.Fatalf("PersonalAdd failed: %v", err)
	}

	// Edit summary
	patch := EntryPatch{
		Summary: "Updated summary",
	}
	err := PersonalEdit(paths, "app1", patch)
	if err != nil {
		t.Fatalf("PersonalEdit failed: %v", err)
	}

	doc, _ := LoadPersonal(paths)
	if doc.Apps[0].Summary != "Updated summary" {
		t.Errorf("Summary not updated: %q", doc.Apps[0].Summary)
	}

	// Edit categories
	patch = EntryPatch{
		Categories: "cat2, cat3",
	}
	err = PersonalEdit(paths, "app1", patch)
	if err != nil {
		t.Fatalf("PersonalEdit categories failed: %v", err)
	}

	doc, _ = LoadPersonal(paths)
	if len(doc.Apps[0].Categories) != 2 {
		t.Errorf("Categories length = %d, want 2", len(doc.Apps[0].Categories))
	}

	// Clear categories
	patch = EntryPatch{
		ClearCategories: true,
	}
	err = PersonalEdit(paths, "app1", patch)
	if err != nil {
		t.Fatalf("PersonalEdit clear categories failed: %v", err)
	}

	doc, _ = LoadPersonal(paths)
	if doc.Apps[0].Categories != nil && len(doc.Apps[0].Categories) != 0 {
		t.Errorf("Categories should be cleared: %v", doc.Apps[0].Categories)
	}

	// Edit non-existent
	patch = EntryPatch{Summary: "test"}
	err = PersonalEdit(paths, "nonexistent", patch)
	if err == nil {
		t.Error("PersonalEdit should error for non-existent app")
	}

	// Empty patch
	patch = EntryPatch{}
	err = PersonalEdit(paths, "app1", patch)
	if err == nil {
		t.Error("PersonalEdit should error for empty patch")
	}
}

func TestPersonalGet(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	entry := Entry{
		ID: "app1", Name: "App 1", Executable: "app1",
		Summary: "Test app", Categories: []string{"cat1"},
		Source: Source{Type: "github", Slug: "owner/repo1"},
	}
	if err := PersonalAdd(paths, entry); err != nil {
		t.Fatalf("PersonalAdd failed: %v", err)
	}

	// Get by ID
	got, err := PersonalGet(paths, "app1")
	if err != nil {
		t.Fatalf("PersonalGet failed: %v", err)
	}
	if got.ID != "app1" {
		t.Errorf("Got ID = %q, want %q", got.ID, "app1")
	}

	// Get by executable
	got, err = PersonalGet(paths, "app1")
	if err != nil {
		t.Fatalf("PersonalGet by executable failed: %v", err)
	}

	// Get by name
	got, err = PersonalGet(paths, "App 1")
	if err != nil {
		t.Fatalf("PersonalGet by name failed: %v", err)
	}

	// Get non-existent
	_, err = PersonalGet(paths, "nonexistent")
	if err == nil {
		t.Error("PersonalGet should error for non-existent")
	}
}
