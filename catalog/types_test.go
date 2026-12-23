// Package catalog provides tests for the catalog types and helper functions.
package catalog

import (
	"strings"
	"testing"
	"time"
)

func TestDefaultSettings(t *testing.T) {
	s := DefaultSettings()
	if !s.OfficialEnabled {
		t.Error("OfficialEnabled should be true by default")
	}
	if !s.PersonalEnabled {
		t.Error("PersonalEnabled should be true by default")
	}
	if s.Remotes == nil {
		t.Error("Remotes should be initialized as empty slice, not nil")
	}
	if len(s.Remotes) != 0 {
		t.Error("Remotes should be empty by default")
	}
}

func TestEmptyDocument(t *testing.T) {
	before := time.Now().UTC().Truncate(time.Second) // RFC3339 has no fractions
	doc := EmptyDocument("test")
	after := time.Now().UTC()

	if doc.Format != FormatName {
		t.Errorf("Format = %q, want %q", doc.Format, FormatName)
	}
	if doc.Version != FormatVer {
		t.Errorf("Version = %d, want %d", doc.Version, FormatVer)
	}
	if doc.Name != "test" {
		t.Errorf("Name = %q, want %q", doc.Name, "test")
	}
	if doc.Apps == nil {
		t.Error("Apps should be initialized as empty slice, not nil")
	}
	if len(doc.Apps) != 0 {
		t.Error("Apps should be empty")
	}

	// Check UpdatedAt is recent
	updated, err := time.Parse(time.RFC3339, doc.UpdatedAt)
	if err != nil {
		t.Errorf("UpdatedAt is not valid RFC3339: %v", err)
	}
	if updated.Before(before) || updated.After(after) {
		t.Errorf("UpdatedAt = %v not within test window", updated)
	}
}

func TestSanitizeID(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{"lowercase", "MyCatalog", "mycatalog"},
		{"with spaces", "My Catalog", "my_catalog"},
		{"with special chars", "My@Catalog#1", "my_catalog_1"},
		{"already valid", "my-catalog_123", "my-catalog_123"},
		{"empty", "", "catalog"},
		{"only special", "@#$%", "____"},
		{"uppercase", "OFFICIAL", "official"},
		{"numbers", "catalog123", "catalog123"},
		{"mixed case", "My_Catalog-Test", "my_catalog-test"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := sanitizeID(tc.input)
			if result != tc.expected {
				t.Errorf("sanitizeID(%q) = %q, want %q", tc.input, result, tc.expected)
			}
		})
	}
}

func TestNormalizeOrigin(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{"github https", "https://github.com/owner/repo", "https://raw.githubusercontent.com/owner/repo/main/catalog.json"},
		{"github http", "http://github.com/owner/repo", "https://raw.githubusercontent.com/owner/repo/main/catalog.json"},
		{"github with tree", "https://github.com/owner/repo/tree/dev", "https://raw.githubusercontent.com/owner/repo/dev/catalog.json"},
		{"github with blob", "https://github.com/owner/repo/blob/main", "https://raw.githubusercontent.com/owner/repo/main/catalog.json"},
		{"github no protocol", "github.com/owner/repo", "https://raw.githubusercontent.com/owner/repo/main/catalog.json"},
		{"raw url", "https://example.com/catalog.json", "https://example.com/catalog.json"},
		{"file url", "file:///path/to/catalog.json", "file:///path/to/catalog.json"},
		{"local path", "/path/to/catalog.json", "/path/to/catalog.json"},
		{"empty", "", ""},
		{"whitespace", "  https://github.com/owner/repo  ", "https://raw.githubusercontent.com/owner/repo/main/catalog.json"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := NormalizeOrigin(tc.input)
			if result != tc.expected {
				t.Errorf("NormalizeOrigin(%q) = %q, want %q", tc.input, result, tc.expected)
			}
		})
	}
}

func TestFirstNonEmpty(t *testing.T) {
	testCases := []struct {
		name     string
		input    []string
		expected string
	}{
		{"first non-empty", []string{"", "first", "second"}, "first"},
		{"all empty", []string{"", "  ", ""}, ""},
		{"single non-empty", []string{"only"}, "only"},
		{"nil slice", nil, ""},
		{"with whitespace", []string{"  ", "  value  ", "other"}, "  value  "},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := firstNonEmpty(tc.input...)
			if result != tc.expected {
				t.Errorf("firstNonEmpty(%v) = %q, want %q", tc.input, result, tc.expected)
			}
		})
	}
}

func TestSplitCSVTypes(t *testing.T) {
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

func TestSettingsAnyEnabledTypes(t *testing.T) {
	testCases := []struct {
		name     string
		settings Settings
		expected bool
	}{
		{"official enabled", Settings{OfficialEnabled: true}, true},
		{"personal enabled", Settings{PersonalEnabled: true}, true},
		{"remote enabled", Settings{Remotes: []RemoteMeta{{Enabled: true}}}, true},
		{"all disabled", Settings{OfficialEnabled: false, PersonalEnabled: false, Remotes: []RemoteMeta{{Enabled: false}}}, false},
		{"no remotes", Settings{OfficialEnabled: false, PersonalEnabled: false}, false},
		{"nil remotes", Settings{OfficialEnabled: false, PersonalEnabled: false, Remotes: nil}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.settings.AnyEnabled()
			if result != tc.expected {
				t.Errorf("AnyEnabled() = %v, want %v", result, tc.expected)
			}
		})
	}
}

func TestEntryToAppmanIndex(t *testing.T) {
	e := Entry{
		ID:         "test-app",
		Name:       "Test App",
		Executable: "test",
		Summary:    "A test application",
		Categories: []string{"utility", "test"},
		Source:     Source{Type: "github", Slug: "owner/repo"},
		Maintainer: "tester",
		Version:    "1.0.0",
	}

	result := EntryToAppmanIndex(e, "personal")

	if result.ID != "test-app" {
		t.Errorf("ID = %q, want %q", result.ID, "test-app")
	}
	if result.Name != "Test App" {
		t.Errorf("Name = %q, want %q", result.Name, "Test App")
	}
	if result.Maintainer != "[personal]" {
		t.Errorf("Maintainer = %q, want %q", result.Maintainer, "[personal]")
	}
	if len(result.Categories) != 2 {
		t.Errorf("Categories length = %d, want 2", len(result.Categories))
	}
	if len(result.Links) != 1 {
		t.Errorf("Links length = %d, want 1", len(result.Links))
	}
	if result.Links[0].Type != "GitHub" {
		t.Errorf("Link type = %q, want %q", result.Links[0].Type, "GitHub")
	}
}

func TestEntryToAppmanIndexWithURL(t *testing.T) {
	e := Entry{
		ID:         "test-app",
		Name:       "Test App",
		Executable: "test",
		Summary:    "A test application",
		Categories: []string{"utility"},
		Source:     Source{Type: "url", URL: "https://example.com/app.AppImage"},
	}

	result := EntryToAppmanIndex(e, "remote")

	if len(result.Links) != 1 {
		t.Errorf("Links length = %d, want 1", len(result.Links))
	}
	if result.Links[0].Type != "Download" {
		t.Errorf("Link type = %q, want %q", result.Links[0].Type, "Download")
	}
	if result.Links[0].URL != "https://example.com/app.AppImage" {
		t.Errorf("Link URL = %q, want %q", result.Links[0].URL, "https://example.com/app.AppImage")
	}
}

func TestEntryToAppmanIndexMinimal(t *testing.T) {
	e := Entry{
		ID:         "minimal",
		Source:     Source{Type: "github", Slug: "owner/repo"},
		Summary:    "",
		Categories: nil,
	}

	result := EntryToAppmanIndex(e, "official")

	if result.ID != "minimal" {
		t.Errorf("ID = %q, want %q", result.ID, "minimal")
	}
	if result.Name != "minimal" {
		t.Errorf("Name = %q, want %q", result.Name, "minimal")
	}
	if result.Summary == "" {
		t.Error("Summary should have fallback value")
	}
	if result.Maintainer != "[official]" {
		t.Errorf("Maintainer = %q, want %q", result.Maintainer, "[official]")
	}
}

func TestToInstallHints(t *testing.T) {
	testCases := []struct {
		name     string
		entry    Entry
		expected InstallHints
	}{
		{
			name: "github source",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Source:  Source{Type: "github", Slug: "owner/repo"},
				Version: "1.0.0",
			},
			expected: InstallHints{
				Name: "app", Executable: "app", From: "owner/repo",
				FromGithub: true, Version: "1.0.0",
			},
		},
		{
			name: "url source",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Source: Source{Type: "url", URL: "https://example.com/app.AppImage"},
			},
			expected: InstallHints{
				Name: "app", Executable: "app", From: "https://example.com/app.AppImage",
				FromGithub: false,
			},
		},
		{
			name: "catalog source",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Source: Source{Type: "catalog", Slug: "official-name"},
			},
			expected: InstallHints{
				Name: "official-name", Executable: "app", From: "",
				FromGithub: false,
			},
		},
		{
			name: "fallback github from slug",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Source: Source{Type: "unknown", Slug: "owner/repo"},
			},
			expected: InstallHints{
				Name: "app", Executable: "app", From: "owner/repo",
				FromGithub: true,
			},
		},
		{
			name: "fallback url from url",
			entry: Entry{
				ID: "app", Name: "App", Executable: "app",
				Source: Source{Type: "unknown", URL: "https://example.com/app.AppImage"},
			},
			expected: InstallHints{
				Name: "app", Executable: "app", From: "https://example.com/app.AppImage",
				FromGithub: false,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ToInstallHints(tc.entry)
			if result.Name != tc.expected.Name {
				t.Errorf("Name = %q, want %q", result.Name, tc.expected.Name)
			}
			if result.Executable != tc.expected.Executable {
				t.Errorf("Executable = %q, want %q", result.Executable, tc.expected.Executable)
			}
			if result.From != tc.expected.From {
				t.Errorf("From = %q, want %q", result.From, tc.expected.From)
			}
			if result.FromGithub != tc.expected.FromGithub {
				t.Errorf("FromGithub = %v, want %v", result.FromGithub, tc.expected.FromGithub)
			}
			if result.Version != tc.expected.Version {
				t.Errorf("Version = %q, want %q", result.Version, tc.expected.Version)
			}
		})
	}
}

func TestResolvePriorityOrder(t *testing.T) {
	// Test that Resolve follows correct priority: personal (0) -> remotes in order (1..)
	// This is more of an integration test, but we can test the logic

	// The Resolve function tests require filesystem setup
	// We'll test the findInDoc helper directly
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
		t.Fatal("findInDoc should find app1 by ID")
	}
	if entry.ID != "app1" {
		t.Errorf("Found entry ID = %q, want %q", entry.ID, "app1")
	}

	// Test find by Name
	entry, ok = findInDoc(doc, "App Two")
	if !ok {
		t.Fatal("findInDoc should find app2 by Name")
	}
	if entry.ID != "app2" {
		t.Errorf("Found entry ID = %q, want %q", entry.ID, "app2")
	}

	// Test find by Executable
	entry, ok = findInDoc(doc, "app3")
	if !ok {
		t.Fatal("findInDoc should find app3 by Executable")
	}
	if entry.ID != "app3" {
		t.Errorf("Found entry ID = %q, want %q", entry.ID, "app3")
	}

	// Test case insensitive
	entry, ok = findInDoc(doc, "APP1")
	if !ok {
		t.Fatal("findInDoc should be case-insensitive")
	}

	// Test not found
	_, ok = findInDoc(doc, "nonexistent")
	if ok {
		t.Error("findInDoc should return false for nonexistent")
	}
}

func TestNormalizeTopicsTypes(t *testing.T) {
	testCases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{"simple", []string{"appimage", "utility", "linux"}, []string{"appimage", "utility", "linux"}},
		{"duplicates", []string{"appimage", "AppImage", "UTILITY"}, []string{"appimage", "utility"}},
		{"empty strings", []string{"appimage", "", "  ", "utility"}, []string{"appimage", "utility"}},
		{"limit 12", []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n"}, nil}, // check limit
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := normalizeTopics(tc.input)
			if tc.expected == nil {
				// Check limit
				if len(result) > 12 {
					t.Errorf("normalizeTopics result length = %d, should be <= 12", len(result))
				}
				return
			}
			if len(result) != len(tc.expected) {
				t.Errorf("normalizeTopics length = %d, want %d", len(result), len(tc.expected))
			}
			for i, v := range tc.expected {
				if i < len(result) && strings.ToLower(result[i]) != strings.ToLower(v) {
					t.Errorf("normalizeTopics[%d] = %q, want %q (case-insensitive)", i, result[i], v)
				}
			}
		})
	}
}
