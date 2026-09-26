// Package index provides access to AppImage release metadata from the Appman index
// and GitHub releases. It fetches and parses release information from remote sources
// to enable interactive version and asset selection during installation.
//
// The package supports two index sources:
//   - Appman index (appimage.github.io catalog): Structured metadata with releases, assets, and architecture filtering
//   - GitHub releases: Direct GitHub API integration for projects not in the Appman catalog
package index

import (
	"appman/logging"
)

var logger = logging.GetLogger()
