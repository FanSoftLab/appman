// Package helpers provides tests for the architecture filtering utilities.
package helpers

import (
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestHasArch(t *testing.T) {
	// We can't actually change GOARCH at runtime, so we test against the current architecture
	// and document what the expected behavior would be for each architecture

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

	// Letter case does not matter.
	if !HasArch("app_" + strings.ToUpper(archMap[0]) + ".AppImage") {
		t.Error("HasArch should ignore letter case")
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

func TestArchsIn(t *testing.T) {
	for name, want := range map[string][]string{
		"App-1.0.AppImage":             nil,
		"App-1.0-x86_64.AppImage":      {"amd64"},
		"App-1.0-x64.AppImage":         {"amd64"},
		"App-1.0-x86.AppImage":         {"386"},
		"App-1.0-arm64.AppImage":       {"arm64"},
		"App-1.0-armv7l.AppImage":      {"arm"},
		"App_AARCH64.AppImage":         {"arm64"},
		"charm-1.0.AppImage":           nil,
		"farm-tool-linux-arm.AppImage": {"arm"},
	} {
		if got := archsIn(name); !slices.Equal(got, want) {
			t.Errorf("archsIn(%q) = %v, want %v", name, got, want)
		}
	}
}
