// Package engine provides accuracy tests for the search engine.
package engine

import (
	"testing"

	"appman/types"
)

// TestSearchAccuracy tests that the search returns relevant results for known queries.
func TestSearchAccuracy(t *testing.T) {
	apps := []types.AppmanIndex{
		{
			ID:         "firefox",
			Name:       "Firefox",
			Summary:    "Fast, private web browser from Mozilla",
			Categories: []string{"network", "browser"},
			Maintainer: "mozilla",
			Links:      []types.AppmanSource{{Type: "GitHub", URL: "https://github.com/mozilla/firefox"}},
		},
		{
			ID:         "firefox-dev",
			Name:       "Firefox Developer Edition",
			Summary:    "Firefox for developers with built-in dev tools",
			Categories: []string{"network", "browser", "development"},
			Maintainer: "mozilla",
		},
		{
			ID:         "chrome",
			Name:       "Google Chrome",
			Summary:    "Fast, secure web browser by Google",
			Categories: []string{"network", "browser"},
			Maintainer: "google",
		},
		{
			ID:         "vscode",
			Name:       "Visual Studio Code",
			Summary:    "Code editor redefined and optimized for building modern web and cloud applications",
			Categories: []string{"development", "editor"},
			Maintainer: "microsoft",
		},
		{
			ID:         "code-oss",
			Name:       "Code - OSS",
			Summary:    "Open source version of Visual Studio Code",
			Categories: []string{"development", "editor"},
			Maintainer: "microsoft",
		},
		{
			ID:         "vim",
			Name:       "Vim",
			Summary:    "Highly configurable text editor built for efficient text editing",
			Categories: []string{"development", "editor", "terminal"},
			Maintainer: "vim",
		},
		{
			ID:         "docker",
			Name:       "Docker",
			Summary:    "Platform for developing, shipping, and running applications in containers",
			Categories: []string{"container", "development"},
			Maintainer: "docker",
		},
		{
			ID:         "kubernetes",
			Name:       "Kubernetes",
			Summary:    "Production-grade container orchestration platform",
			Categories: []string{"container", "orchestration", "cloud"},
			Maintainer: "cncf",
		},
		{
			ID:         "terraform",
			Name:       "Terraform",
			Summary:    "Infrastructure as code tool for provisioning and managing cloud resources",
			Categories: []string{"cloud", "infrastructure", "development"},
			Maintainer: "hashicorp",
		},
		{
			ID:         "postgres",
			Name:       "PostgreSQL",
			Summary:    "Advanced open source relational database",
			Categories: []string{"database", "sql"},
			Maintainer: "postgresql",
		},
	}

	e := NewSearchEngine(EngineOptions{
		CacheMode:     CacheModeDisabled,
		MaxCandidates: 1000,
	})
	err := e.BuildIndex(apps)
	if err != nil {
		t.Fatalf("BuildIndex failed: %v", err)
	}

	testCases := []struct {
		query          string
		expectedFirst  string // ID of expected top result
		expectedInTop3 []string
		notExpected    []string
	}{
		{
			query:          "firefox",
			expectedFirst:  "firefox",
			expectedInTop3: []string{"firefox", "firefox-dev"},
		},
		{
			query:          "browser",
			expectedInTop3: []string{"firefox", "chrome", "firefox-dev"},
		},
		{
			query:          "code editor",
			expectedInTop3: []string{"vscode", "code-oss", "vim"},
		},
		{
			query:          "vscode",
			expectedFirst:  "vscode",
			expectedInTop3: []string{"vscode", "code-oss"},
		},
		{
			query:          "vs code",
			expectedFirst:  "vscode", // query expansion
			expectedInTop3: []string{"vscode", "code-oss"},
		},
		{
			query:          "container",
			expectedInTop3: []string{"docker", "kubernetes"},
		},
		{
			query:          "k8s",
			expectedFirst:  "kubernetes", // abbreviation expansion
			expectedInTop3: []string{"kubernetes"},
		},
		{
			query:          "db",
			expectedInTop3: []string{"postgres"}, // abbreviation expansion
		},
		{
			query:          "terraform",
			expectedFirst:  "terraform",
			expectedInTop3: []string{"terraform"},
		},
		{
			query:          "editor terminal",
			expectedInTop3: []string{"vim"}, // vim is both editor and terminal
		},
	}

	for _, tc := range testCases {
		t.Run(tc.query, func(t *testing.T) {
			opts := SearchOptions{
				Query:     tc.query,
				Limit:     10,
				Diversify: true,
			}
			result, err := e.Search(opts)
			if err != nil {
				t.Fatalf("Search failed: %v", err)
			}

			if len(result.Entries) == 0 {
				t.Errorf("No results for query %q", tc.query)
				return
			}

			// Check first result
			if tc.expectedFirst != "" && result.Entries[0].Entry.ID != tc.expectedFirst {
				t.Errorf("Query %q: expected first=%s, got=%s", tc.query, tc.expectedFirst, result.Entries[0].Entry.ID)
			}

			// Check top 3 contains expected
			if len(tc.expectedInTop3) > 0 {
				found := false
				for i, entry := range result.Entries {
					if i >= 3 {
						break
					}
					for _, expected := range tc.expectedInTop3 {
						if entry.Entry.ID == expected {
							found = true
							break
						}
					}
					if found {
						break
					}
				}
				if !found {
					t.Errorf("Query %q: expected one of %v in top 3, got %v", tc.query, tc.expectedInTop3, getTopIDs(result.Entries, 3))
				}
			}

			// Check not expected
			for _, notExp := range tc.notExpected {
				for _, entry := range result.Entries {
					if entry.Entry.ID == notExp {
						t.Errorf("Query %q: did not expect %s in results", tc.query, notExp)
					}
				}
			}
		})
	}
}

func getTopIDs(entries []ScoredEntry, n int) []string {
	result := make([]string, 0, n)
	for i, e := range entries {
		if i >= n {
			break
		}
		result = append(result, e.Entry.ID)
	}
	return result
}

// TestPositionScoring tests that matches closer to the start of a string score higher.
func TestPositionScoring(t *testing.T) {
	apps := []types.AppmanIndex{
		{
			ID:         "app1",
			Name:       "Firefox Browser",
			Summary:    "A web browser",
			Categories: []string{"network"},
		},
		{
			ID:         "app2",
			Name:       "Browser Firefox",
			Summary:    "Another browser",
			Categories: []string{"network"},
		},
		{
			ID:         "app3",
			Name:       "Some Firefox Thing",
			Summary:    "Yet another",
			Categories: []string{"network"},
		},
	}

	e := NewSearchEngine(EngineOptions{
		CacheMode:     CacheModeDisabled,
		MaxCandidates: 1000,
	})
	err := e.BuildIndex(apps)
	if err != nil {
		t.Fatalf("BuildIndex failed: %v", err)
	}

	// "firefox" at position 0 should rank higher than at position 8
	result, err := e.Search(SearchOptions{Query: "firefox", Limit: 10})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(result.Entries) < 2 {
		t.Fatal("Expected at least 2 results")
	}

	// First result should be "Firefox Browser" (firefox at position 0)
	if result.Entries[0].Entry.ID != "app1" {
		t.Errorf("Expected app1 (Firefox at position 0) first, got %s", result.Entries[0].Entry.ID)
	}
}

// TestCategoryHierarchyFilter tests hierarchical category filtering.
func TestCategoryHierarchyFilter(t *testing.T) {
	apps := []types.AppmanIndex{
		{ID: "app1", Name: "App1", Categories: []string{"editor"}, Summary: "code editor"},
		{ID: "app2", Name: "App2", Categories: []string{"terminal"}, Summary: "terminal emulator"},
		{ID: "app3", Name: "App3", Categories: []string{"utility"}, Summary: "utility tool"},
		{ID: "app4", Name: "App4", Categories: []string{"network"}, Summary: "network tool"},
	}

	e := NewSearchEngine(EngineOptions{
		CacheMode:     CacheModeDisabled,
		MaxCandidates: 1000,
	})
	err := e.BuildIndex(apps)
	if err != nil {
		t.Fatalf("BuildIndex failed: %v", err)
	}

	// Filter by development should include editor, terminal (child categories)
	result, err := e.Search(SearchOptions{
		Query:  "",
		Filter: "category:development",
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	foundEditor := false
	foundTerminal := false
	for _, entry := range result.Entries {
		if entry.Entry.ID == "app1" {
			foundEditor = true
		}
		if entry.Entry.ID == "app2" {
			foundTerminal = true
		}
	}

	if !foundEditor {
		t.Error("Expected editor app in development category filter")
	}
	if !foundTerminal {
		t.Error("Expected terminal app in development category filter")
	}

	// Filter by network should NOT include editor
	result, err = e.Search(SearchOptions{
		Query:  "",
		Filter: "category:network",
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	for _, entry := range result.Entries {
		if entry.Entry.ID == "app1" {
			t.Error("Did not expect editor app in network category filter")
		}
	}
}

// TestQueryExpansion tests that query expansion works correctly.
func TestQueryExpansion(t *testing.T) {
	apps := []types.AppmanIndex{
		{ID: "vscode", Name: "Visual Studio Code", Summary: "Code editor", Categories: []string{"editor"}},
		{ID: "k8s", Name: "Kubernetes", Summary: "Container orchestration", Categories: []string{"container"}},
	}

	e := NewSearchEngine(EngineOptions{
		CacheMode:     CacheModeDisabled,
		MaxCandidates: 1000,
	})
	err := e.BuildIndex(apps)
	if err != nil {
		t.Fatalf("BuildIndex failed: %v", err)
	}

	// Test abbreviation expansion
	result, err := e.Search(SearchOptions{Query: "vscode", Limit: 10})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(result.Entries) == 0 || result.Entries[0].Entry.ID != "vscode" {
		t.Error("Expected vscode result for 'vscode' query")
	}

	result, err = e.Search(SearchOptions{Query: "vs code", Limit: 10})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(result.Entries) == 0 || result.Entries[0].Entry.ID != "vscode" {
		t.Error("Expected vscode result for 'vs code' query")
	}

	result, err = e.Search(SearchOptions{Query: "k8s", Limit: 10})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(result.Entries) == 0 || result.Entries[0].Entry.ID != "k8s" {
		t.Error("Expected k8s result for 'k8s' query")
	}
}

// TestSuggestions tests autocomplete suggestions.
func TestSuggestions(t *testing.T) {
	apps := []types.AppmanIndex{
		{ID: "firefox", Name: "Firefox", Summary: "Web browser", Categories: []string{"network"}},
		{ID: "firefox-dev", Name: "Firefox Developer Edition", Summary: "Dev browser", Categories: []string{"network", "development"}},
		{ID: "chrome", Name: "Chrome", Summary: "Web browser", Categories: []string{"network"}},
		{ID: "vscode", Name: "Visual Studio Code", Summary: "Code editor", Categories: []string{"editor"}},
	}

	e := NewSearchEngine(EngineOptions{
		CacheMode:     CacheModeDisabled,
		MaxCandidates: 1000,
	})
	err := e.BuildIndex(apps)
	if err != nil {
		t.Fatalf("BuildIndex failed: %v", err)
	}

	// Test prefix suggestions
	suggestions := e.Suggest("fire")
	if len(suggestions) == 0 {
		t.Error("Expected suggestions for 'fire'")
	}
	foundFirefox := false
	for _, s := range suggestions {
		if s.Text == "firefox" || s.Text == "firefox-dev" {
			foundFirefox = true
			break
		}
	}
	if !foundFirefox {
		t.Errorf("Expected firefox in suggestions, got %v", suggestions)
	}

	// Test category suggestions
	catSuggestions := e.SuggestCategories("net")
	if len(catSuggestions) == 0 {
		t.Error("Expected category suggestions for 'net'")
	}
	foundNetwork := false
	for _, s := range catSuggestions {
		if s.Text == "network" {
			foundNetwork = true
			break
		}
	}
	if !foundNetwork {
		t.Errorf("Expected network in category suggestions, got %v", catSuggestions)
	}

	// Test popular queries
	popular := e.PopularQueries(5)
	if len(popular) == 0 {
		t.Error("Expected popular queries")
	}
}

// TestDiversification tests that MMR diversification works.
func TestDiversification(t *testing.T) {
	apps := []types.AppmanIndex{
		{ID: "editor1", Name: "Editor One", Summary: "Code editor", Categories: []string{"editor"}},
		{ID: "editor2", Name: "Editor Two", Summary: "Another editor", Categories: []string{"editor"}},
		{ID: "editor3", Name: "Editor Three", Summary: "Third editor", Categories: []string{"editor"}},
		{ID: "browser1", Name: "Browser One", Summary: "Web browser with a page editor", Categories: []string{"network"}},
		{ID: "terminal1", Name: "Terminal One", Summary: "Terminal emulator with an editor", Categories: []string{"terminal"}},
		{ID: "docker1", Name: "Docker", Summary: "Container platform", Categories: []string{"container"}},
	}

	e := NewSearchEngine(EngineOptions{
		CacheMode:     CacheModeDisabled,
		MaxCandidates: 1000,
	})
	err := e.BuildIndex(apps)
	if err != nil {
		t.Fatalf("BuildIndex failed: %v", err)
	}

	// Search with diversification
	result, err := e.Search(SearchOptions{
		Query:     "editor",
		Limit:     3,
		Diversify: true,
	})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	// Should have at least one non-editor in top 3
	categories := make(map[string]int)
	for _, entry := range result.Entries {
		for _, cat := range entry.Entry.Categories {
			categories[cat]++
		}
	}

	if len(categories) < 2 {
		t.Errorf("Expected diversified results with multiple categories, got %v", categories)
	}
}

// TestSearchKeepsAllMatches: a candidate limit must not drop real matches.
func TestSearchKeepsAllMatches(t *testing.T) {
	apps := generateTestApps(3000)
	apps[2999].Name = "Needle"
	e := NewSearchEngine(EngineOptions{CacheMode: CacheModeDisabled, MaxCandidates: 10})
	if err := e.BuildIndex(apps); err != nil {
		t.Fatal(err)
	}
	r, err := e.Search(SearchOptions{Query: "needle"})
	if err != nil || r.TotalHits != 1 {
		t.Errorf("hits = %d, err = %v", r.TotalHits, err)
	}
	r, err = e.Search(SearchOptions{Query: "firefox"})
	if err != nil || r.TotalHits != 150 {
		t.Errorf("hits = %d, want 150, err = %v", r.TotalHits, err)
	}
}

func TestSearchWithoutIndex(t *testing.T) {
	e := NewSearchEngine(EngineOptions{CacheMode: CacheModeDisabled})
	if err := e.BuildIndex(nil); err != nil {
		t.Fatal(err)
	}
	if r, err := e.Search(SearchOptions{Query: "x"}); err != nil || len(r.Entries) != 0 {
		t.Errorf("got %v, %v", r, err)
	}
}
