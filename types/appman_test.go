// Package types provides tests for the core data structures.
package types

import (
	"errors"
	"testing"
)

func TestAppmanDlAssetGetBaseName(t *testing.T) {
	testCases := []struct {
		name     string
		asset    AppmanDlAsset
		expected string
	}{
		{
			name: "download URL with .AppImage",
			asset: AppmanDlAsset{
				Download: "https://github.com/user/repo/releases/download/v1.0/app-x86_64.AppImage",
				Name:     "fallback",
			},
			expected: "app-x86_64.AppImage",
		},
		{
			name: "download URL with query params",
			asset: AppmanDlAsset{
				Download: "https://example.com/app.AppImage?token=abc",
				Name:     "fallback",
			},
			expected: "app.AppImage",
		},
		{
			name: "file:// URL",
			asset: AppmanDlAsset{
				Download: "file:///home/user/app.AppImage",
				Name:     "fallback",
			},
			expected: "app.AppImage",
		},
		{
			name: "Name with .AppImage suffix",
			asset: AppmanDlAsset{
				Download: "",
				Name:     "myapp.AppImage",
			},
			expected: "myapp.AppImage",
		},
		{
			name: "Name without suffix",
			asset: AppmanDlAsset{
				Download: "",
				Name:     "myapp",
			},
			expected: "myapp.AppImage",
		},
		{
			name: "Name with lowercase .appimage",
			asset: AppmanDlAsset{
				Download: "",
				Name:     "myapp.appimage",
			},
			expected: "myapp.appimage",
		},
		{
			name: "empty download and name",
			asset: AppmanDlAsset{
				Download: "",
				Name:     "",
			},
			expected: "download.AppImage",
		},
		{
			name: "Name with path",
			asset: AppmanDlAsset{
				Download: "",
				Name:     "/path/to/myapp",
			},
			expected: "myapp.AppImage",
		},
		{
			name: "Name with dot and slash",
			asset: AppmanDlAsset{
				Download: "",
				Name:     "./myapp",
			},
			expected: "myapp.AppImage",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.asset.GetBaseName()
			if result != tc.expected {
				t.Errorf("GetBaseName() = %q, want %q", result, tc.expected)
			}
		})
	}
}

func TestAppmanReleasesGetReleasesArray(t *testing.T) {
	releases := AppmanReleases{
		Releases: map[int]AppmanRelease{
			0: {Tag: "v1.0.0"},
			1: {Tag: "v1.1.0"},
			2: {Tag: "v2.0.0"},
		},
	}

	result := releases.GetReleasesArray()
	expected := []string{"v1.0.0", "v1.1.0", "v2.0.0"}

	if len(result) != len(expected) {
		t.Errorf("GetReleasesArray() length = %d, want %d", len(result), len(expected))
	}
	for i, v := range expected {
		if result[i] != v {
			t.Errorf("GetReleasesArray()[%d] = %q, want %q", i, result[i], v)
		}
	}
}

func TestAppmanReleasesGetReleasesArrayEmpty(t *testing.T) {
	releases := AppmanReleases{
		Releases: map[int]AppmanRelease{},
	}

	result := releases.GetReleasesArray()
	if len(result) != 0 {
		t.Errorf("GetReleasesArray() for empty map = %v, want empty slice", result)
	}
}

func TestAppmanReleasesGetLatestRelease(t *testing.T) {
	releases := AppmanReleases{
		Releases: map[int]AppmanRelease{
			0: {Tag: "v2.0.0"},
			1: {Tag: "v1.1.0"},
			2: {Tag: "v1.0.0"},
		},
	}

	result := releases.GetLatestRelease()
	if result != "v2.0.0" {
		t.Errorf("GetLatestRelease() = %q, want %q", result, "v2.0.0")
	}
}

func TestAppmanReleasesGetLatestReleaseEmpty(t *testing.T) {
	releases := AppmanReleases{
		Releases: map[int]AppmanRelease{},
	}

	result := releases.GetLatestRelease()
	if result != "" {
		t.Errorf("GetLatestRelease() for empty map = %q, want empty string", result)
	}
}

func TestAppmanReleasesGetAssetsFromTag(t *testing.T) {
	releases := AppmanReleases{
		Releases: map[int]AppmanRelease{
			0: {
				Tag: "v1.0.0",
				Assets: map[string]AppmanDlAsset{
					"amd64": {Name: "app-amd64.AppImage"},
				},
			},
			1: {
				Tag: "v2.0.0",
				Assets: map[string]AppmanDlAsset{
					"arm64": {Name: "app-arm64.AppImage"},
				},
			},
		},
	}

	// Test existing tag
	assets, err := releases.GetAssetsFromTag("v1.0.0")
	if err != nil {
		t.Fatalf("GetAssetsFromTag() returned error: %v", err)
	}
	if len(assets) != 1 {
		t.Errorf("GetAssetsFromTag() length = %d, want 1", len(assets))
	}
	if assets["amd64"].Name != "app-amd64.AppImage" {
		t.Errorf("Asset name = %q, want %q", assets["amd64"].Name, "app-amd64.AppImage")
	}

	// Test non-existing tag
	_, err = releases.GetAssetsFromTag("v3.0.0")
	if err == nil {
		t.Error("GetAssetsFromTag() should return error for non-existing tag")
	}
	var targetErr error = errors.New("could not find tag in release")
	if !errors.Is(err, targetErr) {
		t.Errorf("Error should match expected: %v", err)
	}
}

func TestAppmanReleasesSortByReleaseDate(t *testing.T) {
	releases := AppmanReleases{
		Releases: map[int]AppmanRelease{
			0: {Roll: 3, Tag: "v3.0.0"},
			1: {Roll: 1, Tag: "v1.0.0"},
			2: {Roll: 2, Tag: "v2.0.0"},
		},
	}

	// Test that lower Roll means older
	if !releases.SortByReleaseDate(1, 0) {
		t.Error("Roll 1 should be older than Roll 3")
	}
	if releases.SortByReleaseDate(0, 1) {
		t.Error("Roll 3 should not be older than Roll 1")
	}
	if !releases.SortByReleaseDate(1, 2) {
		t.Error("Roll 1 should be older than Roll 2")
	}
	if releases.SortByReleaseDate(2, 1) {
		t.Error("Roll 2 should not be older than Roll 1")
	}
}

func TestInstallOptionsToRemoveOptions(t *testing.T) {
	opts := InstallOptions{
		Name:                   "test-app",
		Executable:             "test",
		From:                   "https://example.com/app.AppImage",
		FromGithub:             false,
		ForceIntegrate:         true,
		SelectFirst:            true,
		SkipIntegrate:          true,
		DoNotFilter:            false,
		Silent:                 false,
		RemovePreviousVersions: false,
	}

	removeOpts := opts.ToRemoveOptions()

	if removeOpts.Executable != "test" {
		t.Errorf("ToRemoveOptions().Executable = %q, want %q", removeOpts.Executable, "test")
	}
	// Other fields should be zero values
	if removeOpts.NewFilepath != "" {
		t.Errorf("ToRemoveOptions().NewFilepath = %q, want empty", removeOpts.NewFilepath)
	}
	if removeOpts.RemoveInPlace {
		t.Error("ToRemoveOptions().RemoveInPlace should be false")
	}
}

func TestInstallOptionsToRemoveOptionsEmpty(t *testing.T) {
	opts := InstallOptions{}
	removeOpts := opts.ToRemoveOptions()

	if removeOpts.Executable != "" {
		t.Errorf("ToRemoveOptions().Executable = %q, want empty", removeOpts.Executable)
	}
}

func TestAppmanIndexStructure(t *testing.T) {
	idx := AppmanIndex{
		ID:         "test-app",
		Name:       "Test App",
		Image:      "test-icon.png",
		Maintainer: "test-maintainer",
		Summary:    "A test application",
		Links: []AppmanSource{
			{Type: "GitHub", URL: "https://github.com/test/test"},
		},
		Categories: []string{"utility", "test"},
	}

	if idx.ID != "test-app" {
		t.Errorf("ID = %q, want %q", idx.ID, "test-app")
	}
	if len(idx.Categories) != 2 {
		t.Errorf("Categories length = %d, want 2", len(idx.Categories))
	}
	if len(idx.Links) != 1 {
		t.Errorf("Links length = %d, want 1", len(idx.Links))
	}
}

func TestAppmanSourceStructure(t *testing.T) {
	src := AppmanSource{
		Type: "GitHub",
		URL:  "https://github.com/user/repo",
	}

	if src.Type != "GitHub" {
		t.Errorf("Type = %q, want %q", src.Type, "GitHub")
	}
	if src.URL != "https://github.com/user/repo" {
		t.Errorf("URL = %q, want %q", src.URL, "https://github.com/user/repo")
	}
}

func TestAppmanReleaseStructure(t *testing.T) {
	rel := AppmanRelease{
		Roll:       1,
		ID:         "release-1",
		Author:     "author",
		PreRelease: false,
		Releases:   "stable",
		Assets: map[string]AppmanDlAsset{
			"amd64": {Name: "app-amd64.AppImage"},
		},
		Tag:         "v1.0.0",
		PublishedAt: "2024-01-01T00:00:00Z",
	}

	if rel.Tag != "v1.0.0" {
		t.Errorf("Tag = %q, want %q", rel.Tag, "v1.0.0")
	}
	if len(rel.Assets) != 1 {
		t.Errorf("Assets length = %d, want 1", len(rel.Assets))
	}
}
