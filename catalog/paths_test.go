// Package catalog provides tests for the paths functions.
package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvePaths(t *testing.T) {
	tempDir := t.TempDir()

	// Test with localStore provided
	paths, err := ResolvePaths(tempDir)
	if err != nil {
		t.Fatalf("ResolvePaths failed: %v", err)
	}

	if paths.ConfigDir == "" {
		t.Error("ConfigDir should not be empty")
	}
	if paths.SettingsFile == "" {
		t.Error("SettingsFile should not be empty")
	}
	if paths.DataRoot != filepath.Join(tempDir, "catalogs") {
		t.Errorf("DataRoot = %q, want %q", paths.DataRoot, filepath.Join(tempDir, "catalogs"))
	}
	if paths.PersonalDir != filepath.Join(tempDir, "catalogs", "personal") {
		t.Errorf("PersonalDir = %q, want %q", paths.PersonalDir, filepath.Join(tempDir, "catalogs", "personal"))
	}
	if paths.PersonalFile != filepath.Join(tempDir, "catalogs", "personal", "catalog.json") {
		t.Errorf("PersonalFile = %q, want %q", paths.PersonalFile, filepath.Join(tempDir, "catalogs", "personal", "catalog.json"))
	}
	if paths.RemoteRoot != filepath.Join(tempDir, "catalogs", "remote") {
		t.Errorf("RemoteRoot = %q, want %q", paths.RemoteRoot, filepath.Join(tempDir, "catalogs", "remote"))
	}

	// Test with empty localStore (uses XDG data)
	// This requires XDG to be available, so we just verify it doesn't panic
	paths2, err := ResolvePaths("")
	if err != nil {
		t.Logf("ResolvePaths with empty localStore failed (expected in test env): %v", err)
	} else {
		if paths2.ConfigDir == "" {
			t.Error("ConfigDir should not be empty with XDG")
		}
		if paths2.DataRoot == "" {
			t.Error("DataRoot should not be empty with XDG")
		}
	}
}

func TestEnsureDir(t *testing.T) {
	tempDir := t.TempDir()
	dir := filepath.Join(tempDir, "sub", "dir")

	err := ensureDir(dir)
	if err != nil {
		t.Fatalf("ensureDir failed: %v", err)
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("Directory not created: %v", err)
	}
	if !info.IsDir() {
		t.Error("Path is not a directory")
	}
	if info.Mode().Perm() != 0o750 {
		t.Errorf("Directory permissions = %o, want 0750", info.Mode().Perm())
	}
}

func TestEnsureDirExisting(t *testing.T) {
	tempDir := t.TempDir()
	dir := filepath.Join(tempDir, "existing")

	// Create directory first
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("Failed to create dir: %v", err)
	}

	// EnsureDir should not error on existing dir
	err := ensureDir(dir)
	if err != nil {
		t.Errorf("ensureDir failed on existing dir: %v", err)
	}
}
