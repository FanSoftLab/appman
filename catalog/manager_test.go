// Package catalog provides tests for the Manager.
package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewManager(t *testing.T) {
	tempDir := t.TempDir()

	// Test with valid localStore
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)
	if manager == nil {
		t.Fatal("NewManager returned nil manager")
	}
	if manager.Paths.ConfigDir == "" {
		t.Error("Manager Paths.ConfigDir should not be empty")
	}
	if manager.Paths.SettingsFile == "" {
		t.Error("Manager Paths.SettingsFile should not be empty")
	}
	if manager.Paths.DataRoot == "" {
		t.Error("Manager Paths.DataRoot should not be empty")
	}
	if manager.Paths.PersonalFile == "" {
		t.Error("Manager Paths.PersonalFile should not be empty")
	}
	if manager.Paths.RemoteRoot == "" {
		t.Error("Manager Paths.RemoteRoot should not be empty")
	}
}

func TestManagerSettings(t *testing.T) {
	tempDir := t.TempDir()
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)

	// Test Settings()
	settings, err := manager.Settings()
	if err != nil {
		t.Fatalf("Settings() failed: %v", err)
	}
	// Should have defaults
	if !settings.OfficialEnabled {
		t.Error("OfficialEnabled should be true by default")
	}
	if !settings.PersonalEnabled {
		t.Error("PersonalEnabled should be true by default")
	}
}

func TestManagerSetOfficialEnabled(t *testing.T) {
	tempDir := t.TempDir()
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)

	// Disable official
	err = manager.SetOfficialEnabled(false)
	if err != nil {
		t.Fatalf("SetOfficialEnabled(false) failed: %v", err)
	}

	settings, err := manager.Settings()
	if err != nil {
		t.Fatalf("Settings() failed: %v", err)
	}
	if settings.OfficialEnabled {
		t.Error("OfficialEnabled should be false after disable")
	}

	// Enable official
	err = manager.SetOfficialEnabled(true)
	if err != nil {
		t.Fatalf("SetOfficialEnabled(true) failed: %v", err)
	}

	settings, err = manager.Settings()
	if err != nil {
		t.Fatalf("Settings() failed: %v", err)
	}
	if !settings.OfficialEnabled {
		t.Error("OfficialEnabled should be true after enable")
	}
}

func TestManagerSetPersonalEnabled(t *testing.T) {
	tempDir := t.TempDir()
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)

	// Disable personal
	err = manager.SetPersonalEnabled(false)
	if err != nil {
		t.Fatalf("SetPersonalEnabled(false) failed: %v", err)
	}

	settings, err := manager.Settings()
	if err != nil {
		t.Fatalf("Settings() failed: %v", err)
	}
	if settings.PersonalEnabled {
		t.Error("PersonalEnabled should be false after disable")
	}

	// Enable personal
	err = manager.SetPersonalEnabled(true)
	if err != nil {
		t.Fatalf("SetPersonalEnabled(true) failed: %v", err)
	}

	settings, err = manager.Settings()
	if err != nil {
		t.Fatalf("Settings() failed: %v", err)
	}
	if !settings.PersonalEnabled {
		t.Error("PersonalEnabled should be true after enable")
	}
}

func TestManagerSetRemoteEnabled(t *testing.T) {
	tempDir := t.TempDir()
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)

	// First add a remote
	paths := manager.Paths
	origin := testOrigin(t, "catalog.json")
	_, err = AddRemote(paths, origin, "test-remote", true)
	if err != nil {
		t.Fatalf("AddRemote failed: %v", err)
	}

	// Test SetRemoteEnabled
	err = manager.SetRemoteEnabled("test-remote", false)
	if err != nil {
		t.Fatalf("SetRemoteEnabled failed: %v", err)
	}

	settings, err := manager.Settings()
	if err != nil {
		t.Fatalf("Settings() failed: %v", err)
	}

	found := false
	for _, r := range settings.Remotes {
		if r.ID == "test-remote" {
			found = true
			if r.Enabled {
				t.Error("Remote should be disabled")
			}
			break
		}
	}
	if !found {
		t.Error("Remote not found in settings")
	}
}

func TestManagerSetRemoteEnabledNotFound(t *testing.T) {
	tempDir := t.TempDir()
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)

	err = manager.SetRemoteEnabled("nonexistent", true)
	if err == nil {
		t.Error("SetRemoteEnabled should error for non-existent remote")
	}
}

func TestManagerEnableDisable(t *testing.T) {
	tempDir := t.TempDir()
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)

	// Test Enable official
	err = manager.Enable("official")
	if err != nil {
		t.Fatalf("Enable official failed: %v", err)
	}
	settings, _ := manager.Settings()
	if !settings.OfficialEnabled {
		t.Error("Official should be enabled")
	}

	// Test Disable official
	err = manager.Disable("official")
	if err != nil {
		t.Fatalf("Disable official failed: %v", err)
	}
	settings, _ = manager.Settings()
	if settings.OfficialEnabled {
		t.Error("Official should be disabled")
	}

	// Test Enable personal
	err = manager.Enable("personal")
	if err != nil {
		t.Fatalf("Enable personal failed: %v", err)
	}
	settings, _ = manager.Settings()
	if !settings.PersonalEnabled {
		t.Error("Personal should be enabled")
	}

	// Test Disable personal
	err = manager.Disable("personal")
	if err != nil {
		t.Fatalf("Disable personal failed: %v", err)
	}
	settings, _ = manager.Settings()
	if settings.PersonalEnabled {
		t.Error("Personal should be disabled")
	}

	// Test Enable with typo guard
	err = manager.Enable("offical") // typo
	if err != nil {
		t.Fatalf("Enable with typo failed: %v", err)
	}
	settings, _ = manager.Settings()
	if !settings.OfficialEnabled {
		t.Error("Official should be enabled via typo guard")
	}
}

func TestManagerStatus(t *testing.T) {
	tempDir := t.TempDir()
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)

	rows, err := manager.Status()
	if err != nil {
		t.Fatalf("Status() failed: %v", err)
	}

	if len(rows) < 2 {
		t.Errorf("Status should return at least 2 rows (official + personal), got %d", len(rows))
	}

	// Check official row
	if rows[0].Source != IDOfficial {
		t.Errorf("First row source = %q, want %q", rows[0].Source, IDOfficial)
	}
	if rows[0].ID != IDOfficial {
		t.Errorf("First row ID = %q, want %q", rows[0].ID, IDOfficial)
	}

	// Check personal row
	if rows[1].Source != IDPersonal {
		t.Errorf("Second row source = %q, want %q", rows[1].Source, IDPersonal)
	}
}

func TestManagerMoveRemote(t *testing.T) {
	tempDir := t.TempDir()
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)

	// Add multiple remotes
	_, err = AddRemote(manager.Paths, testOrigin(t, "1.json"), "remote1", true)
	if err != nil {
		t.Fatalf("AddRemote 1 failed: %v", err)
	}
	_, err = AddRemote(manager.Paths, testOrigin(t, "2.json"), "remote2", true)
	if err != nil {
		t.Fatalf("AddRemote 2 failed: %v", err)
	}
	_, err = AddRemote(manager.Paths, testOrigin(t, "3.json"), "remote3", true)
	if err != nil {
		t.Fatalf("AddRemote 3 failed: %v", err)
	}

	// Move remote2 up (delta -1)
	err = manager.MoveRemote("remote2", -1)
	if err != nil {
		t.Fatalf("MoveRemote failed: %v", err)
	}

	settings, err := manager.Settings()
	if err != nil {
		t.Fatalf("Settings() failed: %v", err)
	}

	// Check order: remote2, remote1, remote3
	if len(settings.Remotes) != 3 {
		t.Fatalf("Expected 3 remotes, got %d", len(settings.Remotes))
	}
	if settings.Remotes[0].ID != "remote2" {
		t.Errorf("First remote = %q, want %q", settings.Remotes[0].ID, "remote2")
	}
	if settings.Remotes[1].ID != "remote1" {
		t.Errorf("Second remote = %q, want %q", settings.Remotes[1].ID, "remote1")
	}

	// Test boundary - move to top when already at top
	err = manager.MoveRemote("remote2", -1)
	if err == nil {
		t.Error("MoveRemote should error when already at highest priority")
	}

	// Test boundary - move to bottom when already at bottom
	err = manager.MoveRemote("remote3", 1)
	if err == nil {
		t.Error("MoveRemote should error when already at lowest priority")
	}
}

func TestManagerSetRemotePriority(t *testing.T) {
	tempDir := t.TempDir()
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)

	// Add remotes
	_, err = AddRemote(manager.Paths, testOrigin(t, "1.json"), "remote1", true)
	if err != nil {
		t.Fatalf("AddRemote 1 failed: %v", err)
	}
	_, err = AddRemote(manager.Paths, testOrigin(t, "2.json"), "remote2", true)
	if err != nil {
		t.Fatalf("AddRemote 2 failed: %v", err)
	}
	_, err = AddRemote(manager.Paths, testOrigin(t, "3.json"), "remote3", true)
	if err != nil {
		t.Fatalf("AddRemote 3 failed: %v", err)
	}

	// Move remote3 to position 1 (highest)
	err = manager.SetRemotePriority("remote3", 1)
	if err != nil {
		t.Fatalf("SetRemotePriority failed: %v", err)
	}

	settings, err := manager.Settings()
	if err != nil {
		t.Fatalf("Settings() failed: %v", err)
	}

	if settings.Remotes[0].ID != "remote3" {
		t.Errorf("First remote = %q, want %q", settings.Remotes[0].ID, "remote3")
	}

	// Move remote1 to position 3 (lowest)
	err = manager.SetRemotePriority("remote1", 3)
	if err != nil {
		t.Fatalf("SetRemotePriority failed: %v", err)
	}

	settings, err = manager.Settings()
	if err != nil {
		t.Fatalf("Settings() failed: %v", err)
	}

	if settings.Remotes[2].ID != "remote1" {
		t.Errorf("Third remote = %q, want %q", settings.Remotes[2].ID, "remote1")
	}

	// Test bounds clamping
	err = manager.SetRemotePriority("remote2", 0) // should clamp to 1
	if err != nil {
		t.Fatalf("SetRemotePriority with position 0 failed: %v", err)
	}

	err = manager.SetRemotePriority("remote2", 10) // should clamp to len
	if err != nil {
		t.Fatalf("SetRemotePriority with position 10 failed: %v", err)
	}
}

func TestManagerEditRemote(t *testing.T) {
	tempDir := t.TempDir()
	manager, err := NewManager(tempDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	manager.Paths = testPaths(t)

	// Add a remote
	_, err = AddRemote(manager.Paths, testOrigin(t, "catalog.json"), "test-remote", true)
	if err != nil {
		t.Fatalf("AddRemote failed: %v", err)
	}

	// Edit name only
	err = manager.EditRemote("test-remote", "New Name", "")
	if err != nil {
		t.Fatalf("EditRemote name failed: %v", err)
	}

	settings, err := manager.Settings()
	if err != nil {
		t.Fatalf("Settings() failed: %v", err)
	}

	found := false
	for _, r := range settings.Remotes {
		if r.ID == "test-remote" {
			found = true
			if r.Name != "New Name" {
				t.Errorf("Remote name = %q, want %q", r.Name, "New Name")
			}
			break
		}
	}
	if !found {
		t.Error("Remote not found after edit")
	}

	// Test editing non-existent remote
	err = manager.EditRemote("nonexistent", "New Name", "")
	if err == nil {
		t.Error("EditRemote should error for non-existent remote")
	}
}

func TestNoCatalogsMessage(t *testing.T) {
	msg := NoCatalogsMessage()
	if msg == "" {
		t.Error("NoCatalogsMessage should not be empty")
	}
	if !containsStr(msg, "official") {
		t.Error("Message should mention official")
	}
	if !containsStr(msg, "personal") {
		t.Error("Message should mention personal")
	}
	if !containsStr(msg, "add") {
		t.Error("Message should mention add")
	}
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestManagerWithLocalStorePath(t *testing.T) {
	// Test with a specific localStore path
	tempDir := t.TempDir()
	localStore := filepath.Join(tempDir, "appimages")

	manager, err := NewManager(localStore)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	// DataRoot should be under localStore
	expectedDataRoot := filepath.Join(localStore, "catalogs")
	if manager.Paths.DataRoot != expectedDataRoot {
		t.Errorf("DataRoot = %q, want %q", manager.Paths.DataRoot, expectedDataRoot)
	}

	// Personal file should exist after creating personal catalog
	err = EnsurePersonalExists(manager.Paths)
	if err != nil {
		t.Fatalf("EnsurePersonalExists failed: %v", err)
	}

	if _, err := os.Stat(manager.Paths.PersonalFile); os.IsNotExist(err) {
		t.Error("Personal catalog file should exist")
	}
}
