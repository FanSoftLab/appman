package config

import (
	"os"
	"path/filepath"
)

// ExampleNewAppmanDefaultConfig demonstrates creating a default configuration.
func ExampleNewAppmanDefaultConfig() {
	cfg := NewAppmanDefaultConfig()
	_ = cfg // Use cfg for configuration
	// Output:
	// cfg.LocalStore: /home/user/.local/share/appman/v2
	// cfg.IconStore: /home/user/.local/share/appman/v2/icons
	// cfg.IndexStore: /home/user/.local/share/appman/v2/index
	// cfg.Mirror: https://g.srev.in/get-appimage/%s/core.json
}

// ExampleNewAppmanConfig demonstrates loading configuration from a file.
func ExampleNewAppmanConfig() {
	// Create a temporary config file for testing
	tmpDir, err := os.MkdirTemp("", "appman-config-test")
	if err != nil {
		return
	}

	defer func() { _ = os.RemoveAll(tmpDir) }()

	configPath := filepath.Join(tmpDir, "config.ini")

	// Write a sample config
	sampleConfig := `[Appman]
Version = 2
Mirror = https://custom.example.com/%s/core.json
LocalStore = /custom/path
Integrate = yes
`

	// Test file - permissions not security critical (G306 false positive)
	err = os.WriteFile(configPath, []byte(sampleConfig), 0o644) //nolint:gosec // G306: test file permissions not security critical
	if err != nil {
		return
	}

	cfg, err := NewAppmanConfig(configPath)
	if err != nil {
		return
	}

	_ = cfg // Use cfg
	// Output:
	// cfg.Mirror: https://custom.example.com/%s/core.json
	// cfg.LocalStore: /custom/path
	// cfg.Integrate: yes
}
