// Package catalog provides tests for the GitHub enrichment functions.
package catalog

import (
	"context"
	"testing"
)

func TestNormalizeTopics(t *testing.T) {
	testCases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{"simple", []string{"appimage", "utility", "linux"}, []string{"appimage", "utility", "linux"}},
		{"duplicates case-insensitive", []string{"appimage", "AppImage", "UTILITY"}, []string{"appimage", "utility"}},
		{"empty strings filtered", []string{"appimage", "", "  ", "utility"}, []string{"appimage", "utility"}},
		{"limit 12", []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n"}, nil},
		{"whitespace trimmed", []string{"  appimage  ", "utility"}, []string{"appimage", "utility"}},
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
				if i < len(result) && result[i] != v {
					t.Errorf("normalizeTopics[%d] = %q, want %q", i, result[i], v)
				}
			}
		})
	}
}

// TestEnrichEntryFromGitHub requires a GitHub API client and network access.
// These are integration tests that would need a mock GitHub server.
// For unit testing, we test the validation logic.

func TestEnrichEntryFromGitHubValidation(t *testing.T) {
	testCases := []struct {
		name      string
		entry     *Entry
		wantError bool
	}{
		{
			name:      "nil entry",
			entry:     nil,
			wantError: true,
		},
		{
			name: "not github source",
			entry: &Entry{
				ID: "app", Source: Source{Type: "url", URL: "https://example.com/app.AppImage"},
			},
			wantError: true,
		},
		{
			name: "empty slug",
			entry: &Entry{
				ID: "app", Source: Source{Type: "github", Slug: ""},
			},
			wantError: true,
		},
		{
			name: "invalid slug format (no slash)",
			entry: &Entry{
				ID: "app", Source: Source{Type: "github", Slug: "invalidslug"},
			},
			wantError: true,
		},
		{
			name: "invalid slug format (too many slashes)",
			entry: &Entry{
				ID: "app", Source: Source{Type: "github", Slug: "owner/repo/extra"},
			},
			wantError: true,
		},
		{
			name: "empty owner",
			entry: &Entry{
				ID: "app", Source: Source{Type: "github", Slug: "/repo"},
			},
			wantError: true,
		},
		{
			name: "empty repo",
			entry: &Entry{
				ID: "app", Source: Source{Type: "github", Slug: "owner/"},
			},
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := EnrichEntryFromGitHub(context.Background(), tc.entry)
			if tc.wantError {
				if err == nil {
					t.Error("EnrichEntryFromGitHub should return error")
				}
			} else {
				// Valid entries would make network calls, so we expect timeout or network error
				if err != nil {
					t.Logf("EnrichEntryFromGitHub returned error (expected in test env): %v", err)
				}
			}
		})
	}
}

func TestEnrichEntryFromGitHubSetsDefaults(t *testing.T) {
	// This test would require a mock GitHub server.
	// We can test that the function doesn't panic with a valid entry structure
	entry := &Entry{
		ID: "test", Source: Source{Type: "github", Slug: "owner/repo"},
	}

	// Use a context with very short timeout to fail fast
	ctx, cancel := context.WithTimeout(context.Background(), 1)
	defer cancel()

	err := EnrichEntryFromGitHub(ctx, entry)
	// Should timeout, not panic
	if err != nil {
		t.Logf("Expected timeout error: %v", err)
	}
	// Entry should not be modified on timeout (or partially modified)
	// The function may have partially modified the entry before timeout
}
