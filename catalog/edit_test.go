// Package catalog provides tests for the edit functions.
package catalog

import (
	"testing"
)

func TestEntryPatchHasAny(t *testing.T) {
	testCases := []struct {
		name     string
		patch    EntryPatch
		expected bool
	}{
		{"empty", EntryPatch{}, false},
		{"slug", EntryPatch{Slug: "owner/repo"}, true},
		{"executable", EntryPatch{Executable: "app"}, true},
		{"name", EntryPatch{Name: "App"}, true},
		{"summary", EntryPatch{Summary: "desc"}, true},
		{"categories", EntryPatch{Categories: "cat1,cat2"}, true},
		{"homepage", EntryPatch{Homepage: "https://example.com"}, true},
		{"maintainer", EntryPatch{Maintainer: "me"}, true},
		{"notes", EntryPatch{Notes: "notes"}, true},
		{"version", EntryPatch{Version: "1.0.0"}, true},
		{"url", EntryPatch{URL: "https://example.com/app.AppImage"}, true},
		{"clear summary", EntryPatch{ClearSummary: true}, true},
		{"clear categories", EntryPatch{ClearCategories: true}, true},
		{"clear homepage", EntryPatch{ClearHomepage: true}, true},
		{"clear maintainer", EntryPatch{ClearMaintainer: true}, true},
		{"clear notes", EntryPatch{ClearNotes: true}, true},
		{"clear version", EntryPatch{ClearVersion: true}, true},
		{"multiple", EntryPatch{Slug: "owner/repo", Summary: "desc"}, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.patch.HasAny()
			if result != tc.expected {
				t.Errorf("HasAny() = %v, want %v", result, tc.expected)
			}
		})
	}
}

func TestApplyEntryPatch(t *testing.T) {
	testCases := []struct {
		name    string
		entry   Entry
		patch   EntryPatch
		wantErr bool
		check   func(*testing.T, Entry)
	}{
		{
			name: "update slug",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Source: Source{Type: "github", Slug: "owner/old"},
			},
			patch:   EntryPatch{Slug: "owner/new"},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Source.Slug != "owner/new" {
					t.Errorf("Slug = %q, want %q", e.Source.Slug, "owner/new")
				}
				if e.Source.Type != "github" {
					t.Errorf("Source type = %q, want %q", e.Source.Type, "github")
				}
			},
		},
		{
			name: "update url",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{URL: "https://example.com/app.AppImage"},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Source.URL != "https://example.com/app.AppImage" {
					t.Errorf("URL = %q, want %q", e.Source.URL, "https://example.com/app.AppImage")
				}
				if e.Source.Type != "url" {
					t.Errorf("Source type = %q, want %q", e.Source.Type, "url")
				}
			},
		},
		{
			name: "update executable and ID",
			entry: Entry{
				ID: "old", Name: "App", Executable: "old",
				Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{Executable: "new"},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Executable != "new" {
					t.Errorf("Executable = %q, want %q", e.Executable, "new")
				}
				if e.ID != "new" {
					t.Errorf("ID = %q, want %q", e.ID, "new")
				}
				if e.Name != "new" {
					t.Errorf("Name = %q, want %q", e.Name, "new")
				}
			},
		},
		{
			name: "update name only",
			entry: Entry{
				ID: "app", Name: "Old", Executable: "app",
				Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{Name: "New Name"},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Name != "New Name" {
					t.Errorf("Name = %q, want %q", e.Name, "New Name")
				}
				if e.ID != "app" {
					t.Errorf("ID should not change: %q", e.ID)
				}
				if e.Executable != "app" {
					t.Errorf("Executable should not change: %q", e.Executable)
				}
			},
		},
		{
			name: "update summary",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Summary: "Old", Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{Summary: "New summary"},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Summary != "New summary" {
					t.Errorf("Summary = %q, want %q", e.Summary, "New summary")
				}
			},
		},
		{
			name: "clear summary",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Summary: "Old", Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{ClearSummary: true},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Summary != "" {
					t.Errorf("Summary = %q, want empty", e.Summary)
				}
			},
		},
		{
			name: "update categories",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Categories: []string{"old"}, Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{Categories: "cat1, cat2, cat3"},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if len(e.Categories) != 3 {
					t.Errorf("Categories length = %d, want 3", len(e.Categories))
				}
				if e.Categories[0] != "cat1" || e.Categories[1] != "cat2" || e.Categories[2] != "cat3" {
					t.Errorf("Categories = %v, want [cat1 cat2 cat3]", e.Categories)
				}
			},
		},
		{
			name: "clear categories",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Categories: []string{"old"}, Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{ClearCategories: true},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Categories != nil && len(e.Categories) != 0 {
					t.Errorf("Categories should be cleared: %v", e.Categories)
				}
			},
		},
		{
			name: "update homepage",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Homepage: "https://old.com", Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{Homepage: "https://new.com"},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Homepage != "https://new.com" {
					t.Errorf("Homepage = %q, want %q", e.Homepage, "https://new.com")
				}
			},
		},
		{
			name: "clear homepage",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Homepage: "https://old.com", Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{ClearHomepage: true},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Homepage != "" {
					t.Errorf("Homepage = %q, want empty", e.Homepage)
				}
			},
		},
		{
			name: "update maintainer",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Maintainer: "old", Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{Maintainer: "new"},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Maintainer != "new" {
					t.Errorf("Maintainer = %q, want %q", e.Maintainer, "new")
				}
			},
		},
		{
			name: "clear maintainer",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Maintainer: "old", Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{ClearMaintainer: true},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Maintainer != "" {
					t.Errorf("Maintainer = %q, want empty", e.Maintainer)
				}
			},
		},
		{
			name: "update notes",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Notes: "old", Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{Notes: "new notes"},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Notes != "new notes" {
					t.Errorf("Notes = %q, want %q", e.Notes, "new notes")
				}
			},
		},
		{
			name: "clear notes",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Notes: "old", Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{ClearNotes: true},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Notes != "" {
					t.Errorf("Notes = %q, want empty", e.Notes)
				}
			},
		},
		{
			name: "update version",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Version: "1.0.0", Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{Version: "2.0.0"},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Version != "2.0.0" {
					t.Errorf("Version = %q, want %q", e.Version, "2.0.0")
				}
			},
		},
		{
			name: "clear version",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Version: "1.0.0", Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{ClearVersion: true},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				if e.Version != "" {
					t.Errorf("Version = %q, want empty", e.Version)
				}
			},
		},
		{
			name: "invalid slug format",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{Slug: "invalid"},
			wantErr: true,
			check:   nil,
		},
		{
			name: "empty patch",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Source: Source{Type: "github", Slug: "owner/repo"},
			},
			patch:   EntryPatch{},
			wantErr: false,
			check: func(t *testing.T, e Entry) {
				// Should not change anything
				if e.ID != "app" {
					t.Errorf("ID changed: %q", e.ID)
				}
			},
		},
		{
			name:    "nil entry",
			entry:   Entry{},
			patch:   EntryPatch{Summary: "test"},
			wantErr: true,
			check:   nil,
		},
		{
			name: "missing source after patch",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Source: Source{Type: "", Slug: "", URL: ""},
			},
			patch:   EntryPatch{Name: "New"},
			wantErr: true,
			check:   nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Need a pointer to modify
			entry := tc.entry
			err := ApplyEntryPatch(&entry, tc.patch)
			if tc.wantErr {
				if err == nil {
					t.Error("ApplyEntryPatch should return error")
				}
				return
			}
			if err != nil {
				t.Fatalf("ApplyEntryPatch failed: %v", err)
			}
			if tc.check != nil {
				tc.check(t, entry)
			}
		})
	}
}

func TestSplitCSV(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []string
	}{
		{"simple", "a,b,c", []string{"a", "b", "c"}},
		{"with spaces", "a, b, c", []string{"a", "b", "c"}},
		{"trailing comma", "a,b,", []string{"a", "b"}},
		{"empty parts", "a,,b", []string{"a", "b"}},
		{"empty string", "", []string{}},
		{"whitespace only", "  ,  ,  ", []string{}},
		{"single", "only", []string{"only"}},
		{"with spaces around", "  a  ,  b  ", []string{"a", "b"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := splitCSV(tc.input)
			if len(result) != len(tc.expected) {
				t.Errorf("splitCSV(%q) length = %d, want %d", tc.input, len(result), len(tc.expected))
			}
			for i, v := range tc.expected {
				if result[i] != v {
					t.Errorf("splitCSV(%q)[%d] = %q, want %q", tc.input, i, result[i], v)
				}
			}
		})
	}
}

func TestFormatEntryDetail(t *testing.T) {
	e := Entry{
		ID:         "test-app",
		Name:       "Test App",
		Executable: "test",
		Summary:    "A test application",
		Categories: []string{"utility", "test"},
		Homepage:   "https://example.com",
		Maintainer: "tester",
		Notes:      "Some notes",
		Version:    "1.0.0",
		Source:     Source{Type: "github", Slug: "owner/repo"},
	}

	result := FormatEntryDetail(e)

	checks := []string{
		"Test App",
		"executable:  test",
		"id:          test-app",
		"source:      github:owner/repo",
		"version:     1.0.0",
		"summary:     A test application",
		"categories:  utility, test",
		"homepage:    https://example.com",
		"maintainer:  tester",
		"notes:       Some notes",
	}

	for _, check := range checks {
		if !contains(result, check) {
			t.Errorf("FormatEntryDetail output missing %q", check)
		}
	}
}

func TestFormatEntryDetailWithURLSource(t *testing.T) {
	e := Entry{
		ID:         "test-app",
		Name:       "Test App",
		Executable: "test",
		Source:     Source{Type: "url", URL: "https://example.com/app.AppImage"},
	}

	result := FormatEntryDetail(e)

	if !contains(result, "source:      url:https://example.com/app.AppImage") {
		t.Errorf("FormatEntryDetail should show URL source: %s", result)
	}
}

func TestFormatEntryDetailMinimal(t *testing.T) {
	e := Entry{
		ID:     "minimal",
		Source: Source{Type: "github", Slug: "owner/repo"},
	}

	result := FormatEntryDetail(e)

	if !contains(result, "minimal") {
		t.Error("FormatEntryDetail should show ID as name")
	}
	if !contains(result, "source:      github:owner/repo") {
		t.Error("FormatEntryDetail should show source")
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
