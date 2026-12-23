// Package logging provides tests for the logger initialization.
package logging

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetLoggerSingleton(t *testing.T) {
	// Reset Logger for test
	originalLogger := shared
	shared = nil
	defer func() { shared = originalLogger }()

	logger1 := GetLogger()
	if logger1 == nil {
		t.Fatal("GetLogger() returned nil")
	}

	logger2 := GetLogger()
	if logger2 != logger1 {
		t.Error("GetLogger() should return the same instance (singleton)")
	}
}

func TestGetLoggerCreatesLogFile(t *testing.T) {
	// Reset Logger for test
	originalLogger := shared
	shared = nil
	defer func() { shared = originalLogger }()

	// Use a temp directory for config
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// Call GetLogger which should create the log file
	logger := GetLogger()
	if logger == nil {
		t.Fatal("GetLogger() returned nil")
	}

	// Check that log file was created
	configDir := filepath.Join(tempDir, ".config", "appman")
	logPath := filepath.Join(configDir, "appman.log")

	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		t.Errorf("Log file was not created at %s", logPath)
	}
}

func TestGetLoggerWithDebugEnv(t *testing.T) {
	// Reset Logger for test
	originalLogger := shared
	shared = nil
	defer func() { shared = originalLogger }()

	// Set APPMAN_DEBUG=1
	os.Setenv("APPMAN_DEBUG", "1")
	defer os.Unsetenv("APPMAN_DEBUG")

	// Use a temp directory for config
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	logger := GetLogger()
	if logger == nil {
		t.Fatal("GetLogger() returned nil with APPMAN_DEBUG=1")
	}
}

func TestGetConfigDir(t *testing.T) {
	// Test with a valid home directory
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	configDir, err := getConfigDir()
	if err != nil {
		t.Fatalf("getConfigDir() returned error: %v", err)
	}

	expected := filepath.Join(tempDir, ".config", "appman")
	if configDir != expected {
		t.Errorf("getConfigDir() = %q, want %q", configDir, expected)
	}
}

func TestGetConfigDirNoHome(t *testing.T) {
	// Test with empty HOME (should error)
	originalHome := os.Getenv("HOME")
	os.Unsetenv("HOME")
	defer os.Setenv("HOME", originalHome)

	_, err := getConfigDir()
	if err == nil {
		t.Error("getConfigDir() should return error when HOME is not set")
	}
}
