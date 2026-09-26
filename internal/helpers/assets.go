// Package helpers provides shared utility functions used across the appman application.
// It includes interactive survey prompts, file operations, network checks,
// architecture filtering, and asset management utilities.
//
// This package is internal and not intended for external use.
package helpers

import "appman/types"

// GetFirst returns the first asset from the map (iteration order is non-deterministic).
// Used as a fallback when no specific asset selection is needed.
//
// Parameters:
//   - assets: Map of architecture key to AppmanDlAsset.
//
// Returns the first AppmanDlAsset in the map, or a zero-value AppmanDlAsset if the map is empty.
func GetFirst(assets map[string]types.AppmanDlAsset) types.AppmanDlAsset {
	for _, v := range assets {
		return v
	}

	return types.AppmanDlAsset{}
}
