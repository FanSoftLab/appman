// Package helpers provides tests for the architecture filtering utilities.
package helpers

import (
	"runtime"
	"testing"
)

func TestHasArch(t *testing.T) {
	// Save original GOARCH
	originalGOARCH := runtime.GOARCH
	defer func() {
		// We can't actually change GOARCH at runtime, so we test against the current architecture
		// and document what the expected behavior would be for each architecture
	}()

	currentArch := runtime.GOARCH
	archMap := ARCH[currentArch]

	if len(archMap) == 0 {
		t.Logf("No architecture mapping for %s, HasArch will always return false", currentArch)
		// Test that it returns false for any input when no mapping exists
		if HasArch("any_string") {
			t.Error("HasArch should return false when GOARCH has no mapping")
		}
		return
	}

	t.Logf("Testing HasArch for GOARCH=%s with mappings: %v", currentArch, archMap)

	// Test with a matching architecture string
	for _, arch := range archMap {
		testName := "app_" + arch + "_linux.AppImage"
		if !HasArch(testName) {
			t.Errorf("HasArch(%q) should return true for matching arch %q", testName, arch)
		}
	}

	// Test with non-matching architecture
	if HasArch("app_unknown_arch_linux.AppImage") {
		t.Error("HasArch should return false for unknown architecture")
	}

	// Test empty string
	if HasArch("") {
		t.Error("HasArch should return false for empty string")
	}

	// Test case sensitivity - should be case-sensitive per implementation
	// (the implementation uses strings.Contains which is case-sensitive)
	if HasArch("app_AMD64_linux.AppImage") && currentArch == "amd64" {
		// This might pass if the mapping contains "amd64" but we search for "AMD64"
		// strings.Contains is case-sensitive so this should be false
		t.Log("Case sensitivity test: AMD64 vs amd64")
	}
}

func TestARCHMapCompleteness(t *testing.T) {
	// Verify that ARCH map has entries for common architectures
	expectedArches := []string{"amd64", "386", "arm", "arm64"}

	for _, arch := range expectedArches {
		if _, ok := ARCH[arch]; !ok {
			t.Errorf("ARCH map missing entry for %s", arch)
		} else if len(ARCH[arch]) == 0 {
			t.Errorf("ARCH map entry for %s is empty", arch)
		}
	}

	// Verify each entry has at least one alias
	for arch, aliases := range ARCH {
		if len(aliases) == 0 {
			t.Errorf("ARCH[%s] has no aliases", arch)
		}
		for _, alias := range aliases {
			if alias == "" {
				t.Errorf("ARCH[%s] contains empty alias", arch)
			}
		}
	}
}
