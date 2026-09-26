// Package config handles appman configuration management.
// It provides functionality to load, create, and interactively configure appman settings
// including AppImage storage paths, mirror URLs, icon themes, and desktop integration preferences.
//
// Configuration is stored as an INI file in the XDG config directory (~/.config/appman/v2/config.ini).
// The package supports migration from older configuration versions and provides
// an interactive setup wizard for first-time users.
package config

import "appman/logging"

var logger = logging.GetLogger()
