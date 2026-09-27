// Package helpers provides shared utility functions used across the appman application.
// It includes interactive survey prompts, file operations, network checks,
// architecture filtering, and asset management utilities.
//
// This package is internal and not intended for external use.
package helpers

import (
	"runtime"
	"strings"
)

// ARCH maps Go architecture identifiers to their common alternative names.
// Used for filtering AppImage releases by compatible architecture.
var ARCH = map[string][]string{
	"amd64": {"x86_64", "amd64", "x64"},
	"386":   {"i386", "i686", "x86"},
	"arm":   {"armhf", "armv7", "arm"},
	"arm64": {"aarch64", "arm64"},
}

// HasArch checks if a filename contains an architecture identifier matching the current GOARCH.
// It looks up the current runtime.GOARCH in the ARCH map and checks if any of the
// associated architecture strings appear in the filename (case-sensitive).
//
// Parameters:
//   - name: The filename or asset name to check (e.g., "app-x86_64.AppImage").
//
// Returns true if the filename contains a matching architecture identifier, false otherwise.
// Returns false if GOARCH is not in the ARCH map.
func HasArch(name string) bool {
	arch := ARCH[runtime.GOARCH]
	for i := range arch {
		if strings.Contains(name, arch[i]) {
			return true
		}
	}

	return false
}
