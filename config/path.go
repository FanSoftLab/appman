// Package config handles appman configuration management.
// It provides functionality to load, create, and interactively configure appman settings
// including AppImage storage paths, mirror URLs, icon themes, and desktop integration preferences.
//
// Configuration is stored as an INI file in the XDG config directory (~/.config/appman/v2/config.ini).
// The package supports migration from older configuration versions and provides
// an interactive setup wizard for first-time users.
package config

import (
	"os"

	"github.com/adrg/xdg"
)

// GetPath returns the path to the appman configuration file.
// It first checks the APPMAN_CONFIG environment variable, then falls back to the
// XDG-compliant configuration path (~/.config/appman/v2/config.ini).
func GetPath() (string, error) {
	// get configuration path
	logger.Debug("Get configuration path")

	appmanXdgCompliantConfigPath, err := xdg.ConfigFile("appman/v2/config.ini")
	if err != nil {
		return "", err
	}

	appmanConfigPath := os.Getenv("APPMAN_CONFIG")
	if appmanConfigPath == "" {
		logger.Debug("Didn't find $APPMAN_CONFIG. Fallback to XDG")

		appmanConfigPath = appmanXdgCompliantConfigPath
	}

	return appmanConfigPath, nil
}
