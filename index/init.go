// Package index provides access to AppImage release metadata from the Appman catalog
// and GitHub releases. It fetches and parses release information from remote sources
// to enable interactive version and asset selection during installation.
//
// The package supports two index sources:
//   - Appman catalog (appimage.github.io): Structured metadata with releases, assets, and architecture filtering
//   - GitHub releases: Direct GitHub API integration for projects not in the Appman catalog
//
// Key functions:
//   - GetAppmanReleases: Fetches all releases for an application from the Appman catalog
//   - AppmanSurveyUserReleases: Interactive selection of release and architecture from Appman catalog
//   - GitHubSurveyUserReleases: Interactive selection of release and asset from GitHub releases
//
// Example usage:
//
//	ctx := context.Background()
//	cfg, _ := config.NewAppmanDefaultConfig()
//	releases, err := GetAppmanReleases(ctx, "firefox", *cfg)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Found %d releases for firefox\n", len(releases.Releases))
package index

import (
	"appman/logging"
)

var logger = logging.GetLogger()
