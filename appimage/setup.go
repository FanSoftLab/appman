// Package appimage provides functionality for installing, updating, and managing AppImages.
// It handles downloading AppImages from various sources (GitHub releases, Appman index, direct URLs),
// extracting icons and desktop files, creating system integration (desktop entries, symlinks),
// and managing the local AppImage index.
//
// Key operations:
//   - Install: Download and integrate AppImages from multiple sources
//   - Update: Check for and apply updates using embedded update information or fallback methods
//   - Remove: Cleanly uninstall AppImages and associated system integration
//   - List: Enumerate installed AppImages
//   - Upgrade: Bulk update all installed AppImages
package appimage

import (
	"appman/logging"
)

var logger = logging.GetLogger()
