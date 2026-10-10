// Package catalog provides tests for the settings functions.
package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSettings(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Test loading non-existent (should return defaults)
	settings, err := LoadSettings(paths)
	if err != nil {
		t.Fatalf("LoadSettings failed: %v", err)
	}
	if !settings.OfficialEnabled {
		t.Error("OfficialEnabled should be true by default")
	}
	if !settings.PersonalEnabled {
		t.Error("PersonalEnabled should be true by default")
	}
	if settings.Remotes == nil {
		t.Error("Remotes should be initialized as empty slice, not nil")
	}

	// Test loading existing file
	settings = Settings{
		OfficialEnabled: false,
		PersonalEnabled: false,
		Remotes: []RemoteMeta{
			{ID: "remote1", Name: "Remote 1", Origin: "https://example.com/1.json", Enabled: true},
		},
	}
	if err := SaveSettings(paths, settings); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	loaded, err := LoadSettings(paths)
	if err != nil {
		t.Fatalf("LoadSettings failed: %v", err)
	}
	if loaded.OfficialEnabled {
		t.Error("OfficialEnabled should be false")
	}
	if loaded.PersonalEnabled {
		t.Error("PersonalEnabled should be false")
	}
	if len(loaded.Remotes) != 1 {
		t.Errorf("Remotes length = %d, want 1", len(loaded.Remotes))
	}
	if loaded.Remotes[0].ID != "remote1" {
		t.Errorf("Remote ID = %q, want %q", loaded.Remotes[0].ID, "remote1")
	}
}

func TestLoadSettingsNilRemotes(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Create settings file with nil remotes
	settings := Settings{
		OfficialEnabled: true,
		PersonalEnabled: true,
		Remotes:         nil,
	}
	if err := SaveSettings(paths, settings); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	loaded, err := LoadSettings(paths)
	if err != nil {
		t.Fatalf("LoadSettings failed: %v", err)
	}
	if loaded.Remotes == nil {
		t.Error("Remotes should be normalized to empty slice")
	}
	if len(loaded.Remotes) != 0 {
		t.Error("Remotes should be empty")
	}
}

func TestSaveSettings(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	settings := Settings{
		OfficialEnabled: true,
		PersonalEnabled: true,
		Remotes: []RemoteMeta{
			{ID: "remote1", Name: "Remote 1", Origin: "https://example.com/1.json", Enabled: true},
		},
	}

	err := SaveSettings(paths, settings)
	if err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(paths.SettingsFile); os.IsNotExist(err) {
		t.Error("Settings file not created")
	}

	// Verify atomic write
	tmpFile := paths.SettingsFile + ".tmp"
	if _, err := os.Stat(tmpFile); err == nil {
		t.Error("Temporary file should be cleaned up after rename")
	}
}

func TestSaveSettingsCreatesDir(t *testing.T) {
	tempDir := t.TempDir()
	paths, _ := ResolvePaths(tempDir)

	// Ensure config dir doesn't exist
	if _, err := os.Stat(paths.ConfigDir); err == nil {
		t.Fatal("Config dir should not exist initially")
	}

	settings := DefaultSettings()
	err := SaveSettings(paths, settings)
	if err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	// Dir should be created
	if _, err := os.Stat(paths.ConfigDir); os.IsNotExist(err) {
		t.Error("Config dir should be created")
	}
}

func TestSettingsAnyEnabled(t *testing.T) {
	testCases := []struct {
		name     string
		settings Settings
		expected bool
	}{
		{"official enabled", Settings{OfficialEnabled: true}, true},
		{"personal enabled", Settings{PersonalEnabled: true}, true},
		{"remote enabled", Settings{Remotes: []RemoteMeta{{Enabled: true}}}, true},
		{"all disabled", Settings{OfficialEnabled: false, PersonalEnabled: false, Remotes: []RemoteMeta{{Enabled: false}}}, false},
		{"no remotes", Settings{OfficialEnabled: false, PersonalEnabled: false}, false},
		{"nil remotes", Settings{OfficialEnabled: false, PersonalEnabled: false, Remotes: nil}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.settings.AnyEnabled()
			if result != tc.expected {
				t.Errorf("AnyEnabled() = %v, want %v", result, tc.expected)
			}
		})
	}
}
