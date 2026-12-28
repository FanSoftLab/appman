// Package helpers provides shared utility functions used across the appman application.
// It includes interactive survey prompts, file operations, network checks,
// architecture filtering, and asset management utilities.
//
// This package is internal and not intended for external use.
package helpers

import (
	"errors"
	"sort"

	"appman/types"
)

// AppmanAssetNameArray extracts the Name field from a map of AppmanDlAsset into a slice.
// Used to build the choice list for interactive asset selection.
//
// Parameters:
//   - assets: Map of architecture key to AppmanDlAsset.
//
// Returns a slice of asset names.
func AppmanAssetNameArray(assets map[string]types.AppmanDlAsset) []string {
	var arr []string
	for i := range assets {
		arr = append(arr, assets[i].Name)
	}
	// Map order is random; --select-first must always pick the same asset.
	sort.Strings(arr)

	return arr
}

// GetAssetFromName looks up an asset by its exact name in the asset map.
//
// Parameters:
//   - assets: Map of architecture key to AppmanDlAsset.
//   - assetName: The exact name of the asset to find.
//
// Returns the matching AppmanDlAsset, or an error if no asset with that name exists.
func GetAssetFromName(assets map[string]types.AppmanDlAsset, assetName string) (types.AppmanDlAsset, error) {
	for i := range assets {
		if assets[i].Name == assetName {
			return assets[i], nil
		}
	}

	return types.AppmanDlAsset{}, errors.New("could not find asset with name")
}

// GetFilteredAssets filters assets by the current system architecture.
// It uses HasArch() to keep only assets whose filenames contain the current GOARCH identifier.
// If filtering results in an empty set, it returns the original unfiltered assets
// to let the user choose manually.
//
// Parameters:
//   - assets: Map of architecture key to AppmanDlAsset.
//
// Returns a filtered map containing only architecture-compatible assets, or the original
// map if no assets match the current architecture.
func GetFilteredAssets(assets map[string]types.AppmanDlAsset) map[string]types.AppmanDlAsset {
	filteredAssets := map[string]types.AppmanDlAsset{}

	for k, v := range assets {
		if HasArch(v.Name) {
			filteredAssets[k] = v
		}
	}

	logger.Debug("Filtered list received", filteredAssets)

	// No name has the current architecture. Drop the names that have another
	// one: "App-1.0.AppImage" next to "App-1.0-arm64.AppImage" is for x86_64.
	if len(filteredAssets) == 0 {
		for k, v := range assets {
			if !IsForeignArch(v.Name) {
				filteredAssets[k] = v
			}
		}
	}

	// Nothing fits: return the full list and let the user choose.
	if len(filteredAssets) == 0 {
		logger.Debug("no releases were found in the filtered list")
		return assets
	}

	return filteredAssets
}
