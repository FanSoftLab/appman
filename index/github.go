// Package index provides access to AppImage release metadata from the Appman index
// and GitHub releases. It fetches and parses release information from remote sources
// to enable interactive version and asset selection during installation.
//
// The package supports two index sources:
//   - Appman index (appimage.github.io catalog): Structured metadata with releases, assets, and architecture filtering
//   - GitHub releases: Direct GitHub API integration for projects not in the Appman catalog
package index

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"appman/config"
	"appman/internal/helpers"
	"appman/types"
	"github.com/google/go-github/v31/github"
)

func getRelease(releases []*github.RepositoryRelease, tag string) *github.RepositoryRelease {
	for i := range releases {
		if *releases[i].TagName == tag {
			return releases[i]
		}
	}

	return nil
}

func getAsset(assets []*github.ReleaseAsset, name string) *github.ReleaseAsset {
	for i := range assets {
		if *assets[i].Name == name {
			return assets[i]
		}
	}

	return nil
}

// GitHubSurveyUserReleases fetches releases from a GitHub repository and prompts the user
// to select a release and AppImage asset. It handles the interactive flow:
//  1. Parse the repository slug from options.From (format: "owner/repo")
//  2. Fetch all releases via GitHub API
//  3. Present a fuzzy finder for release selection (defaulting to latest)
//  4. Filter assets to only .AppImage files
//  5. Present a fuzzy finder for asset selection
//
// Parameters:
//   - ctx: Context for the HTTP request.
//   - options: InstallOptions containing the GitHub repo slug in From field.
//   - _unusedConfig: The appman configuration (unused but kept for API consistency).
//
// Returns a AppmanDlAsset with the selected asset's name, download URL, and size in MB,
// or an error if the repository has no releases, no AppImage assets, or the user cancels.
func GitHubSurveyUserReleases(ctx context.Context, options types.InstallOptions, _ config.Store) (types.AppmanDlAsset, error) {
	var asset types.AppmanDlAsset

	logger.Debugf("Creating github client")

	client := github.NewClient(nil)

	slugProcessed := strings.Split(options.From, "/")

	owner, repo := slugProcessed[len(slugProcessed)-2], slugProcessed[len(slugProcessed)-1]
	logger.Debugf("Fetching releases from %s/%s", owner, repo)

	releases, _, err := client.Repositories.ListReleases(ctx, owner, repo, &github.ListOptions{})
	if err != nil {
		return asset, err
	}

	var tags []string
	for k := range releases {
		tags = append(tags, *releases[k].TagName)
	}

	if tags == nil {
		return types.AppmanDlAsset{}, errors.New("no release found")
	}

	releaseUserResponse, err := helpers.InteractiveSurvey(helpers.InteractiveSurveyOptions{
		Classifier: "release",
		Array:      tags,
		Default:    tags[0],
		Options:    options,
	})
	if err != nil {
		return types.AppmanDlAsset{}, err
	}

	release := getRelease(releases, releaseUserResponse)
	if release == nil {
		return types.AppmanDlAsset{}, errors.New("invalid asset selected")
	}

	var assets []string

	for i := range release.Assets {
		if strings.HasSuffix(*release.Assets[i].Name, ".AppImage") || strings.HasSuffix(*release.Assets[i].Name, ".appimage") {
			assets = append(assets, *release.Assets[i].Name)
		}
	}

	assetsUserResponse, err := helpers.InteractiveSurvey(helpers.InteractiveSurveyOptions{
		Classifier: "asset",
		Array:      assets,
		Default:    assets[0],
		Options:    options,
	})
	if err != nil {
		return types.AppmanDlAsset{}, err
	}

	// get the asset from the map, based on the filename
	assetGitHub := getAsset(release.Assets, assetsUserResponse)
	if assetGitHub == nil {
		return types.AppmanDlAsset{}, err
	}

	return types.AppmanDlAsset{
		Name:     *assetGitHub.Name,
		Download: *assetGitHub.BrowserDownloadURL,
		Size:     strconv.Itoa(*assetGitHub.Size/1_000_000) + " MB",
	}, err
}
