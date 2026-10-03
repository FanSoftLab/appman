package config

import (
	"os"
	"path/filepath"
)

// ExampleNewAppmanDefaultConfig demonstrates creating a default configuration.
func ExampleNewAppmanDefaultConfig() {
	cfg, _ := NewAppmanDefaultConfig()
	_ = cfg
	// Output:
	// cfg.LocalStore: /home/user/.local/applications
	// cfg.IconStore: /home/user/.local/applications/icons
	// cfg.IndexStore: /home/user/.local/applications/index
	// cfg.Mirror: https://g.srev.in/get-appimage/%s/core.json
}

// ExampleNewAppmanConfig demonstrates loading configuration from a JSON file.
func ExampleNewAppmanConfig() {
	tmpDir, err := os.MkdirTemp("", "appman-config-test")
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	configPath := filepath.Join(tmpDir, "config.json")
	sampleConfig := `{
  "version": 1,
  "mirror": "https://custom.example.com/%s/core.json",
  "local_store": "/custom/path",
  "integrate": "yes"
}
`
	if err := os.WriteFile(configPath, []byte(sampleConfig), 0o644); err != nil {
		return
	}

	cfg, err := NewAppmanConfig(configPath)
	if err != nil {
		return
	}
	_ = cfg
	// Output:
	// cfg.Mirror: https://custom.example.com/%s/core.json
	// cfg.LocalStore: /custom/path
	// cfg.Integrate: yes
}
