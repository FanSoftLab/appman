// Package helpers provides tests for the version comparison utilities.
package helpers

import (
	"testing"
	"time"
)

func TestCompareVersions(t *testing.T) {
	testCases := []struct {
		name     string
		a, b     string
		expected int // -1: a < b, 0: equal, 1: a > b
	}{
		// Semver comparisons
		{"semver equal", "1.0.0", "1.0.0", 0},
		{"semver a < b", "1.0.0", "1.0.1", -1},
		{"semver a > b", "1.0.1", "1.0.0", 1},
		{"semver major diff", "1.0.0", "2.0.0", -1},
		{"semver major diff reverse", "2.0.0", "1.0.0", 1},
		{"semver with v prefix", "v1.0.0", "v1.0.0", 0},
		{"semver with v prefix mixed", "v1.0.0", "1.0.0", 0},
		{"semver 4 parts", "1.2.3.4", "1.2.3.5", -1},
		{"semver missing minor", "1.0", "1.0.0", 0},
		{"semver missing patch", "1", "1.0.0", 0},

		// Empty string handling
		{"a empty", "", "1.0.0", -1},
		{"b empty", "1.0.0", "", 1},
		{"both empty", "", "", 0},

		// Non-semver strings
		{"non-semver equal case-insensitive", "CONTINUOUS", "continuous", 0},
		{"non-semver different", "continuous", "nightly", 0}, // incomparable
		{"date-like", "20240101", "20240102", 0},             // incomparable without dates

		// Whitespace handling
		{"whitespace trimmed", " 1.0.0 ", "1.0.0", 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := CompareVersions(tc.a, tc.b)
			if result != tc.expected {
				t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, result, tc.expected)
			}
		})
	}
}

func TestParseSemverParts(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []int
		ok       bool
	}{
		{"simple", "1.2.3", []int{1, 2, 3}, true},
		{"with v prefix", "v1.2.3", []int{1, 2, 3}, true},
		{"4 parts", "1.2.3.4", []int{1, 2, 3, 4}, true},
		{"missing minor", "1.0", []int{1, 0}, true},
		{"missing patch", "1", []int{1}, true},
		{"with suffix", "1.2.3-beta", []int{1, 2, 3}, true},
		{"with underscore", "1.2.3_linux", []int{1, 2, 3}, true},
		{"invalid", "abc", nil, false},
		{"empty", "", nil, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, ok := parseSemverParts(tc.input)
			if ok != tc.ok {
				t.Errorf("parseSemverParts(%q) ok = %v, want %v", tc.input, ok, tc.ok)
			}
			if ok && len(result) != len(tc.expected) {
				t.Errorf("parseSemverParts(%q) length = %d, want %d", tc.input, len(result), len(tc.expected))
			}
			for i, v := range tc.expected {
				if result[i] != v {
					t.Errorf("parseSemverParts(%q)[%d] = %d, want %d", tc.input, i, result[i], v)
				}
			}
		})
	}
}

func TestCompareIntSlices(t *testing.T) {
	testCases := []struct {
		name     string
		a, b     []int
		expected int
	}{
		{"equal", []int{1, 2, 3}, []int{1, 2, 3}, 0},
		{"a < b", []int{1, 2, 3}, []int{1, 2, 4}, -1},
		{"a > b", []int{1, 2, 4}, []int{1, 2, 3}, 1},
		{"different lengths a shorter", []int{1, 2}, []int{1, 2, 3}, -1},
		{"different lengths b shorter", []int{1, 2, 3}, []int{1, 2}, 1},
		{"empty vs non-empty", []int{}, []int{1}, -1},
		{"both empty", []int{}, []int{}, 0},
		{"zero padding", []int{1, 0, 0}, []int{1}, 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := compareIntSlices(tc.a, tc.b)
			if result != tc.expected {
				t.Errorf("compareIntSlices(%v, %v) = %d, want %d", tc.a, tc.b, result, tc.expected)
			}
		})
	}
}

func TestParseDate(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected time.Time
	}{
		{"RFC3339", "2024-01-01T12:00:00Z", time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)},
		{"RFC3339Nano", "2024-01-01T12:00:00.123456789Z", time.Date(2024, 1, 1, 12, 0, 0, 123456789, time.UTC)},
		{"date only", "2024-01-01", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"with timezone", "2024-01-01 12:00:00 -0700 MST", time.Date(2024, 1, 1, 19, 0, 0, 0, time.UTC)},
		{"empty", "", time.Time{}},
		{"whitespace", "  ", time.Time{}},
		{"invalid", "not-a-date", time.Time{}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := parseDate(tc.input)
			if !result.Equal(tc.expected) {
				t.Errorf("parseDate(%q) = %v, want %v", tc.input, result, tc.expected)
			}
		})
	}
}

func TestIsNewer(t *testing.T) {
	testCases := []struct {
		name          string
		currentVer    string
		candidateVer  string
		currentDate   string
		candidateDate string
		force         bool
		expected      bool
	}{
		// Version comparison
		{"newer version", "1.0.0", "1.0.1", "", "", false, true},
		{"older version", "1.0.1", "1.0.0", "", "", false, false},
		{"same version", "1.0.0", "1.0.0", "", "", false, false},

		// Force flag
		{"force different versions", "1.0.0", "1.0.1", "", "", true, true},
		{"force same version", "1.0.0", "1.0.0", "", "", true, true},

		// Date fallback
		{"newer date", "1.0.0", "1.0.0", "2024-01-01", "2024-01-02", false, true},
		{"older date", "1.0.0", "1.0.0", "2024-01-02", "2024-01-01", false, false},
		{"same date", "1.0.0", "1.0.0", "2024-01-01", "2024-01-01", false, false},

		// Non-semver with dates
		{"non-semver newer date", "continuous", "continuous", "2024-01-01", "2024-01-02", false, true},

		// Non-semver without dates (different tags)
		{"non-semver different tags", "continuous", "nightly", "", "", false, true},

		// Empty versions
		{"current empty", "", "1.0.0", "", "", false, true},
		{"candidate empty", "1.0.0", "", "", "", false, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := IsNewer(tc.currentVer, tc.candidateVer, tc.currentDate, tc.candidateDate, tc.force)
			if result != tc.expected {
				t.Errorf("IsNewer(%q, %q, %q, %q, %v) = %v, want %v",
					tc.currentVer, tc.candidateVer, tc.currentDate, tc.candidateDate, tc.force, result, tc.expected)
			}
		})
	}
}

func TestDeriveAssetPattern(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []string
	}{
		{"standard", "bruno_4.2.0_arm64_linux.AppImage", []string{"arm64", "linux"}},
		{"amd64", "app_1.0.0_amd64_linux.AppImage", []string{"amd64", "linux"}},
		{"x86_64", "app_1.0.0_x86_64_linux.AppImage", []string{"x86_64", "linux"}},
		{"armhf", "app_1.0.0_armhf_linux.AppImage", []string{"armhf", "linux"}},
		{"with musl", "app_1.0.0_x86_64_linux_musl.AppImage", []string{"x86_64", "linux", "musl"}},
		{"with glibc", "app_1.0.0_x86_64_linux_glibc.AppImage", []string{"x86_64", "linux", "glibc"}},
		{"no arch", "app_1.0.0_linux.AppImage", []string{"linux"}},
		{"empty", "", nil},
		{"no suffix", "app_1.0.0_amd64_linux", []string{"amd64", "linux"}},
		{"version only", "1.0.0", nil},
		{"mixed case", "App_1.0.0_AMD64_Linux.AppImage", []string{"amd64", "linux"}},
		{"with nvidia", "app_1.0.0_x86_64_linux_nvidia.AppImage", []string{"x86_64", "linux", "nvidia"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := DeriveAssetPattern(tc.input)
			if len(result) != len(tc.expected) {
				t.Errorf("DeriveAssetPattern(%q) length = %d, want %d", tc.input, len(result), len(tc.expected))
			}
			for i, v := range tc.expected {
				if i < len(result) && result[i] != v {
					t.Errorf("DeriveAssetPattern(%q)[%d] = %q, want %q", tc.input, i, result[i], v)
				}
			}
		})
	}
}

func TestMatchAssetPattern(t *testing.T) {
	testCases := []struct {
		name     string
		asset    string
		pattern  []string
		expected bool
	}{
		{"match all", "app_amd64_linux.AppImage", []string{"amd64", "linux"}, true},
		{"match one", "app_amd64.AppImage", []string{"amd64"}, true},
		{"no match", "app_arm64.AppImage", []string{"amd64"}, false},
		{"empty pattern", "app.AppImage", []string{}, false},
		{"case insensitive", "APP_AMD64_LINUX.AppImage", []string{"amd64", "linux"}, true},
		{"partial match fails", "app_amd64.AppImage", []string{"amd64", "linux"}, false},
		{"extra tokens in name", "app_amd64_linux_musl.AppImage", []string{"amd64", "linux"}, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := MatchAssetPattern(tc.asset, tc.pattern)
			if result != tc.expected {
				t.Errorf("MatchAssetPattern(%q, %v) = %v, want %v", tc.asset, tc.pattern, result, tc.expected)
			}
		})
	}
}

func TestLooksLikeVersionToken(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected bool
	}{
		{"semver", "1.2.3", true},
		{"semver with v", "v1.2.3", true},
		{"v prefix only", "v1", true},
		{"digits only", "123", true},
		{"date-like", "20240101", true},
		{"empty", "", false},
		{"whitespace", "  ", false},
		{"letters", "abc", false},
		{"mixed", "v1.2.3-beta", false}, // contains non-digit after v
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := LooksLikeVersionToken(tc.input)
			if result != tc.expected {
				t.Errorf("LooksLikeVersionToken(%q) = %v, want %v", tc.input, result, tc.expected)
			}
		})
	}
}
