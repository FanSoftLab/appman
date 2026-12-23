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
	"fmt"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"time"

	"appman/config"
	"appman/internal/helpers"
	"appman/internal/httpx"
	"appman/tui"
	"appman/types"
	"github.com/buger/jsonparser"
)

// GetAppmanReleases fetches and parses release metadata for an AppImage from the Appman catalog.
// It queries the configured mirror URL (typically https://g.srev.in/get-appimage/{executable}/core.json)
// and extracts the author, source information, and all releases with their assets.
//
// Parameters:
//   - ctx: Context for the HTTP request.
//   - executable: The AppImage executable name (used to construct the catalog URL).
//   - config: The appman configuration containing the Mirror URL template.
//
// Returns a populated AppmanReleases struct with all release metadata, or an error
// if the HTTP request fails, the JSON is malformed, or required fields are missing.
func GetAppmanReleases(ctx context.Context, executable string, config config.Store) (*types.AppmanReleases, error) {
	targetURL := buildMirrorURL(config.Mirror, executable)

	body, err := fetchReleaseData(ctx, targetURL)
	if err != nil {
		return nil, err
	}

	appmanReleases, err := parseReleaseData(body)
	if err != nil {
		return nil, err
	}

	logger.Debugf("Found %d releases", len(appmanReleases.Releases))

	return appmanReleases, nil
}

// errNoCandidate means the catalog has no release data for the app.
var errNoCandidate = errors.New("this app does not provide any candidate for installation")

func buildMirrorURL(mirror, executable string) string {
	return strings.ReplaceAll(mirror, "%s", url.PathEscape(executable))
}

func fetchReleaseData(ctx context.Context, targetURL string) ([]byte, error) {
	logger.Debugf("Fetching %s", targetURL)

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, fmt.Errorf("unsupported URL scheme: %s", parsedURL.Scheme)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := httpx.NewClient(30 * time.Second).Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK:
		return httpx.ReadAll(resp.Body, httpx.MaxDocumentSize)
	case http.StatusNotFound:
		return nil, errNoCandidate
	default:
		return nil, fmt.Errorf("catalog returned HTTP %d", resp.StatusCode)
	}
}

func parseReleaseData(body []byte) (*types.AppmanReleases, error) {
	appmanReleases := &types.AppmanReleases{}

	// Mirror sometimes returns the JSON literal false when core.json is missing.
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" || trimmed == "false" || trimmed == "null" {
		return nil, errNoCandidate
	}

	owner, err := jsonparser.GetString(body, "owner")
	if err != nil {
		return nil, errNoCandidate
	}

	appmanReleases.Author = owner

	sourceType, err := jsonparser.GetString(body, "source", "type")
	if err != nil {
		return nil, errors.New("this app has no source type attribute, report it at https://github.com/AppImage/appimage.github.io")
	}

	sourceURL, err := jsonparser.GetString(body, "source", "url")
	if err != nil {
		return nil, errors.New("this app has no source type attribute, report it at https://github.com/AppImage/appimage.github.io")
	}

	appmanReleases.Source = types.AppmanSource{Type: sourceType, URL: sourceURL}
	appmanReleases.Releases = make(map[int]types.AppmanRelease)

	err = jsonparser.ObjectEach(body, parseReleaseEntry(appmanReleases))
	if err != nil {
		return nil, err
	}

	return appmanReleases, nil
}

func parseReleaseEntry(appmanReleases *types.AppmanReleases) func(key, value []byte, _ jsonparser.ValueType, _ int) error {
	return func(key, value []byte, _ jsonparser.ValueType, _ int) error {
		k := string(key)

		i, err := strconv.Atoi(k)
		if err != nil {
			return nil //nolint:nilerr // skip non-integer keys intentionally
		}

		isPreRelease, err := getBool(value, "prerelease")
		if err != nil {
			return err
		}

		tag, err := getString(value, "tag")
		if err != nil {
			return err
		}

		publishedAt, err := getString(value, "published_at")
		if err != nil {
			return err
		}

		assets, err := parseAssets(value)
		if err != nil {
			return err
		}

		appmanReleases.Releases[i] = types.AppmanRelease{
			PreRelease:  isPreRelease,
			Assets:      assets,
			Tag:         tag,
			PublishedAt: publishedAt,
		}

		return nil
	}
}

func parseAssets(value []byte) (map[string]types.AppmanDlAsset, error) {
	assetsMap := map[string]types.AppmanDlAsset{}

	err := jsonparser.ObjectEach(value, func(key_, value_ []byte, _ jsonparser.ValueType, _ int) error {
		k := string(key_)

		name, err := getString(value_, "name")
		if err != nil {
			return err
		}

		download, err := getString(value_, "download")
		if err != nil {
			return err
		}

		size, err := getString(value_, "size")
		if err != nil {
			return err
		}

		assetsMap[k] = types.AppmanDlAsset{
			Name:     name,
			Download: download,
			Size:     size,
		}

		return nil
	}, "assets")

	return assetsMap, err
}

func getString(data []byte, key string) (string, error) {
	return jsonparser.GetString(data, key)
}

func getBool(data []byte, key string) (bool, error) {
	return jsonparser.GetBoolean(data, key)
}

// matchTag finds version in tags, with or without a leading "v".
func matchTag(tags []string, version string) string {
	want := strings.TrimPrefix(strings.ToLower(version), "v")
	for _, t := range tags {
		if strings.TrimPrefix(strings.ToLower(t), "v") == want {
			return t
		}
	}
	return ""
}

// AppmanSurveyUserReleases fetches releases from the Appman catalog and prompts the user to select
// a version and architecture-specific asset. It handles the full interactive flow:
//  1. Fetch all releases from the Appman catalog
//  2. Present a fuzzy finder for release selection (defaulting to latest)
//  3. Filter assets by current architecture (unless DoNotFilter is set)
//  4. Present a fuzzy finder for asset selection
//
// Parameters:
//   - ctx: Context for the HTTP request.
//   - options: InstallOptions containing the app name and filtering preferences.
//   - config: The appman configuration containing the Mirror URL.
//
// Returns the selected AppmanDlAsset (with name, download URL, and size), the selected version tag,
// the published date, or an error if no releases are found, the user cancels, or any step fails.
func AppmanSurveyUserReleases(ctx context.Context, options types.InstallOptions, config config.Store) (types.InstallResult, error) {
	logger.Debugf("Fetching releases from api for %s", options.Name)

	releases, err := GetAppmanReleases(ctx, options.Name, config)
	if err != nil {
		return types.InstallResult{}, err
	}

	tags := releases.GetReleasesArray()
	if options.Version != "" {
		tag := matchTag(tags, options.Version)
		if tag == "" {
			return types.InstallResult{}, fmt.Errorf("version %q is not in the catalog", options.Version)
		}
		tags = []string{tag}
	}

	// let the user decide which version to install
	releaseUserResponse, err := helpers.InteractiveSurvey(helpers.InteractiveSurveyOptions{
		Classifier: "release",
		Array:      tags,
		Default:    releases.GetLatestRelease(),
		Options:    options,
	})
	if err != nil {
		return types.InstallResult{}, err
	}

	// get selected version
	logger.Debugf("Downloading %s \n", tui.Yellow(releaseUserResponse))

	assets, err := releases.GetAssetsFromTag(releaseUserResponse)
	if err != nil {
		return types.InstallResult{}, err
	}

	logger.Debugf("Running on GOARCH: %s", runtime.GOARCH)

	var filteredAssets map[string]types.AppmanDlAsset

	if options.DoNotFilter {
		logger.Debug("Explicitly not filtering")

		filteredAssets = assets
	} else {
		logger.Debugf("Filtering assets based on ARCH")

		filteredAssets = helpers.GetFilteredAssets(assets)
	}

	assetsUserResponse, err := helpers.InteractiveSurvey(helpers.InteractiveSurveyOptions{
		Classifier: "asset",
		Array:      helpers.AppmanAssetNameArray(filteredAssets),
		Default:    "",
		Options:    options,
	})
	if err != nil {
		return types.InstallResult{}, err
	}

	// get the asset from the map, based on the filename
	asset, err := helpers.GetAssetFromName(filteredAssets, assetsUserResponse)
	if err != nil {
		return types.InstallResult{}, err
	}

	// Find the published date for the selected release
	var publishedAt string
	for i := range releases.Releases {
		if releases.Releases[i].Tag == releaseUserResponse {
			publishedAt = releases.Releases[i].PublishedAt
			break
		}
	}

	logger.Debug(asset)

	return types.InstallResult{
		Asset:     asset,
		Version:   releaseUserResponse,
		UpdatedAt: publishedAt,
	}, nil
}
