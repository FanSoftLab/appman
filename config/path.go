// Package config path helpers.
package config

import (
	"os"

	"github.com/adrg/xdg"
)

// GetPath returns the path to the appman configuration JSON file.
// Checks APPMAN_CONFIG, then XDG path ~/.config/appman/config.json.
func GetPath() (string, error) {
	logger.Debug("Get configuration path")

	xdgPath, err := xdg.ConfigFile("appman/config.json")
	if err != nil {
		return "", err
	}

	if p := os.Getenv("APPMAN_CONFIG"); p != "" {
		return p, nil
	}

	logger.Debug("Didn't find $APPMAN_CONFIG. Fallback to XDG")
	return xdgPath, nil
}
