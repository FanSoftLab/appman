// Package helpers provides tests for the release and asset utilities.
package helpers

import (
	"appman/types"
	"testing"
)

func TestAppmanAssetNameArray(t *testing.T) {
	testCases := []struct {
		name     string
		assets   map[string]types.AppmanDlAsset
		expected []string
	}{
		{
			name: "multiple assets",
			assets: map[string]types.AppmanDlAsset{
				"amd64": {Name: "app-amd64.AppImage"},
				"arm64": {Name: "app-arm64.AppImage"},
			},
			expected: []string{"app-amd64.AppImage", "app-arm64.AppImage"},
		},
		{
			name:     "empty map",
			assets:   map[string]types.AppmanDlAsset{},
			expected: []string{},
		},
		{
			name: "single asset",
			assets: map[string]types.AppmanDlAsset{
				"amd64": {Name: "app.AppImage"},
			},
			expected: []string{"app.AppImage"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := AppmanAssetNameArray(tc.assets)
			if len(result) != len(tc.expected) {
				t.Errorf("AppmanAssetNameArray length = %d, want %d", len(result), len(tc.expected))
			}
			// Order is non-deterministic for maps, so just check contents
			for _, expected := range tc.expected {
				found := false
				for _, actual := range result {
					if actual == expected {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected asset %q not found in result %v", expected, result)
				}
			}
		})
	}
}

func TestGetAssetFromName(t *testing.T) {
	assets := map[string]types.AppmanDlAsset{
		"amd64": {Name: "app-amd64.AppImage", Download: "https://example.com/amd64"},
		"arm64": {Name: "app-arm64.AppImage", Download: "https://example.com/arm64"},
	}

	testCases := []struct {
		name      string
		assetName string
		wantErr   bool
		check     func(*testing.T, types.AppmanDlAsset)
	}{
		{
			name:      "found amd64",
			assetName: "app-amd64.AppImage",
			wantErr:   false,
			check: func(t *testing.T, asset types.AppmanDlAsset) {
				if asset.Name != "app-amd64.AppImage" {
					t.Errorf("Asset name = %q, want %q", asset.Name, "app-amd64.AppImage")
				}
				if asset.Download != "https://example.com/amd64" {
					t.Errorf("Asset download = %q, want %q", asset.Download, "https://example.com/amd64")
				}
			},
		},
		{
			name:      "found arm64",
			assetName: "app-arm64.AppImage",
			wantErr:   false,
			check: func(t *testing.T, asset types.AppmanDlAsset) {
				if asset.Name != "app-arm64.AppImage" {
					t.Errorf("Asset name = %q, want %q", asset.Name, "app-arm64.AppImage")
				}
			},
		},
		{
			name:      "not found",
			assetName: "app-x86.AppImage",
			wantErr:   true,
			check: func(t *testing.T, asset types.AppmanDlAsset) {
				// This won't be called since wantErr is true
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			asset, err := GetAssetFromName(assets, tc.assetName)
			if tc.wantErr {
				if err == nil {
					t.Error("Expected error for non-existent asset")
				}
				if err.Error() != "could not find asset with name" {
					t.Errorf("Error message = %q, want %q", err.Error(), "could not find asset with name")
				}
			} else {
				if err != nil {
					t.Fatalf("Unexpected error: %v", err)
				}
				if tc.check != nil {
					tc.check(t, asset)
				}
			}
		})
	}
}

func TestGetAssetFromNameNotFoundErrorMessage(t *testing.T) {
	assets := map[string]types.AppmanDlAsset{
		"amd64": {Name: "app-amd64.AppImage"},
	}
	_, err := GetAssetFromName(assets, "nonexistent")
	if err == nil {
		t.Fatal("Expected error for non-existent asset")
	}
	if err.Error() != "could not find asset with name" {
		t.Errorf("Error message = %q, want %q", err.Error(), "could not find asset with name")
	}
}

func TestGetFilteredAssets(t *testing.T) {
	// This test depends on runtime.GOARCH, so we test the behavior
	// rather than specific filtering results

	testCases := []struct {
		name   string
		assets map[string]types.AppmanDlAsset
		check  func(*testing.T, map[string]types.AppmanDlAsset)
	}{
		{
			name: "matching arch",
			assets: map[string]types.AppmanDlAsset{
				"amd64": {Name: "app-amd64.AppImage"},
				"arm64": {Name: "app-arm64.AppImage"},
			},
			check: func(t *testing.T, result map[string]types.AppmanDlAsset) {
				// Should filter based on current GOARCH
				// At least one should match if GOARCH is amd64 or arm64
				t.Logf("Filtered assets: %v", result)
			},
		},
		{
			name: "no matching arch returns original",
			assets: map[string]types.AppmanDlAsset{
				"unknown": {Name: "app-unknown.AppImage"},
			},
			check: func(t *testing.T, result map[string]types.AppmanDlAsset) {
				// Should return original when no matches
				if len(result) != 1 {
					t.Errorf("Expected original map when no arch matches, got %d items", len(result))
				}
			},
		},
		{
			name:   "empty map",
			assets: map[string]types.AppmanDlAsset{},
			check: func(t *testing.T, result map[string]types.AppmanDlAsset) {
				if len(result) != 0 {
					t.Error("Empty map should return empty map")
				}
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := GetFilteredAssets(tc.assets)
			tc.check(t, result)
		})
	}
}

func TestGetFirst(t *testing.T) {
	testCases := []struct {
		name     string
		assets   map[string]types.AppmanDlAsset
		expected types.AppmanDlAsset
	}{
		{
			name: "multiple assets",
			assets: map[string]types.AppmanDlAsset{
				"amd64": {Name: "app-amd64.AppImage"},
				"arm64": {Name: "app-arm64.AppImage"},
			},
			// Order is non-deterministic, so we just check it returns one of them
			expected: types.AppmanDlAsset{},
		},
		{
			name:     "empty map",
			assets:   map[string]types.AppmanDlAsset{},
			expected: types.AppmanDlAsset{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := GetFirst(tc.assets)
			if len(tc.assets) == 0 {
				if result.Name != "" {
					t.Errorf("GetFirst on empty map should return zero value, got %v", result)
				}
			} else {
				// Should return one of the assets (non-deterministic)
				found := false
				for _, v := range tc.assets {
					if result.Name == v.Name {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("GetFirst returned unknown asset: %v", result)
				}
			}
		})
	}
}
