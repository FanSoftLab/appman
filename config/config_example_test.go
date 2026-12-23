package config

import (
	"fmt"
	"os"
	"path/filepath"
)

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
	fmt.Println("cfg.Mirror:", cfg.Mirror)
	fmt.Println("cfg.LocalStore:", cfg.LocalStore)
	fmt.Println("cfg.Integrate:", cfg.Integrate)
	// Output:
	// cfg.Mirror: https://custom.example.com/%s/core.json
	// cfg.LocalStore: /custom/path
	// cfg.Integrate: yes
}
