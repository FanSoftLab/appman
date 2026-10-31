package appimage

import (
	"testing"

	"appman/internal/helpers"
)

// TestIsNewerGitHubVersions tests version comparison for GitHub releases
func TestIsNewerGitHubVersions(t *testing.T) {
	tests := []struct {
		name         string
		currentVer   string
		candidateVer string
		currentDate  string
		candidateDate string
		force        bool
		want         bool
	}{
		{
			name:         "semver major update",
			currentVer:   "1.0.0",
			candidateVer: "2.0.0",
			want:         true,
		},
		{
			name:         "semver minor update",
			currentVer:   "1.0.0",
			candidateVer: "1.1.0",
			want:         true,
		},
		{
			name:         "semver patch update",
			currentVer:   "1.0.0",
			candidateVer: "1.0.1",
			want:         true,
		},
		{
			name:         "semver downgrade",
			currentVer:   "2.0.0",
			candidateVer: "1.0.0",
			want:         false,
		},
		{
			name:         "same version",
			currentVer:   "1.0.0",
			candidateVer: "1.0.0",
			want:         false,
		},
		{
			name:         "same version with force",
			currentVer:   "1.0.0",
			candidateVer: "1.0.0",
			force:        true,
			want:         true,
		},
		{
			name:         "different non-semver tags without dates",
			currentVer:   "v1.0",
			candidateVer: "v1.1",
			want:         true,
		},
		{
			name:         "rolling release same tag",
			currentVer:   "latest",
			candidateVer: "latest",
			want:         false,
		},
		{
			name:         "rolling release different tag",
			currentVer:   "latest",
			candidateVer: "v1.0",
			want:         true,
		},
		{
			name:           "dates used when versions equal",
			currentVer:     "1.0.0",
			candidateVer:   "1.0.0",
			currentDate:    "2024-01-01T00:00:00Z",
			candidateDate:  "2024-01-02T00:00:00Z",
			want:           true,
		},
		{
			name:           "dates not used when version comparison is definitive",
			currentVer:     "2.0.0",
			candidateVer:   "1.0.0",
			currentDate:    "2024-01-01T00:00:00Z",
			candidateDate:  "2024-01-02T00:00:00Z",
			want:           false, // CompareVersions returns 1 (a > b), dates not consulted
		},
		{
			name:         "empty current version",
			currentVer:   "",
			candidateVer: "1.0.0",
			want:         true,
		},
		{
			name:         "empty candidate version",
			currentVer:   "1.0.0",
			candidateVer: "",
			want:         false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := helpers.IsNewer(tc.currentVer, tc.candidateVer, tc.currentDate, tc.candidateDate, tc.force)
			if got != tc.want {
				t.Errorf("IsNewer(%q, %q, %q, %q, %v) = %v, want %v",
					tc.currentVer, tc.candidateVer, tc.currentDate, tc.candidateDate, tc.force, got, tc.want)
			}
		})
	}
}

// TestCompareVersions tests version comparison function
func TestCompareVersions(t *testing.T) {
	tests := []struct {
		name     string
		a        string
		b        string
		expected int // -1 if a<b, 0 if equal, 1 if a>b
	}{
		{"semver equal", "1.0.0", "1.0.0", 0},
		{"semver a < b", "1.0.0", "1.1.0", -1},
		{"semver a > b", "2.0.0", "1.0.0", 1},
		{"semver major", "1.0.0", "2.0.0", -1},
		{"semver minor", "1.0.0", "1.1.0", -1},
		{"semver patch", "1.0.0", "1.0.1", -1},
		{"v prefix", "v1.0.0", "v1.1.0", -1},
		{"no prefix vs v prefix", "1.0.0", "v1.0.0", 0},
		{"non-semver equal", "latest", "latest", 0},
		{"non-semver different", "latest", "stable", 0}, // incomparable
		{"empty a", "", "1.0.0", -1},
		{"empty b", "1.0.0", "", 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := helpers.CompareVersions(tc.a, tc.b)
			if got != tc.expected {
				t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.expected)
			}
		})
	}
}