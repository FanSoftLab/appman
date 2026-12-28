// Package types defines the core data structures used across the appman application.
// It contains configuration options, installation parameters, release metadata,
// and asset information structures that are shared between packages.
package types

import (
	"errors"
	"path"
	"strings"
)

// AppmanDlAsset represents a downloadable AppImage asset from a release.
// It contains the filename, download URL, and human-readable size string.
type AppmanDlAsset struct {
	Name     string `json:"name"`
	Download string `json:"download"`
	Size     string `json:"size"`
	// SHA256 and SHA1 are the expected checksums in hex. Empty means unknown.
	SHA256 string `json:"sha256,omitempty"`
	SHA1   string `json:"-"`
}

// GetBaseName returns the base filename used when storing the AppImage.
// Prefer the download URL basename (correct for direct URL installs); fall back to Name.
func (asset AppmanDlAsset) GetBaseName() string {
	if asset.Download != "" {
		u := asset.Download
		if i := strings.Index(u, "?"); i >= 0 {
			u = u[:i]
		}
		u = strings.TrimPrefix(u, "file://")
		b := path.Base(u)
		if b != "" && b != "." && b != "/" && b != ".." {
			return b
		}
	}
	if asset.Name != "" {
		b := path.Base(asset.Name)
		if b != "" && b != "." {
			// Ensure .AppImage suffix for bare executable names
			if !strings.HasSuffix(strings.ToLower(b), ".appimage") {
				return b + ".AppImage"
			}
			return b
		}
	}
	return "download.AppImage"
}

// AppmanIndex represents an entry in the Appman AppImage catalog index (index.min.json).
// It contains metadata about an application available for installation.
type AppmanIndex struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Image      string         `json:"image"`
	Maintainer string         `json:"maintainer"`
	Summary    string         `json:"summary"`
	Links      []AppmanSource `json:"links"`
	Categories []string       `json:"categories"`
}

// AppmanRelease represents a single release of an AppImage in the Appman catalog.
// It includes version metadata and a map of architecture-specific assets.
type AppmanRelease struct {
	Roll        int
	ID          string                   `json:"id"`
	Author      string                   `json:"author"`
	PreRelease  bool                     `json:"prerelease"`
	Releases    string                   `json:"releases"`
	Assets      map[string]AppmanDlAsset `json:"assets"`
	Tag         string                   `json:"tag"`
	PublishedAt string                   `json:"published_at"`
}

// AppmanSource represents a source link for an AppImage (e.g., GitHub, website).
type AppmanSource struct {
	Type string
	URL  string
}

// AppmanReleases aggregates all releases for a single AppImage from the Appman catalog.
// It provides methods to access releases, sort them, and extract assets.
type AppmanReleases struct {
	Releases map[int]AppmanRelease
	Author   string
	Source   AppmanSource
}

// GetReleasesArray returns a slice of all release tags in the order stored.
// The slice is ordered by the map's integer keys (typically chronological).
func (r AppmanReleases) GetReleasesArray() []string {
	arr := make([]string, 0, len(r.Releases))
	// keys := make([]int, 0, len(r.Releases))
	// logger.Debug(r.Releases)
	for i := 0; i < len(r.Releases); i++ {
		arr = append(arr, r.Releases[i].Tag)
	}

	return arr
}

// SortByReleaseDate compares two releases by their Roll field (lower = older).
// This can be used with sort.Slice to sort releases chronologically.
//
// Parameters:
//   - i, j: Indices into the Releases map.
//
// Returns true if release i is older than release j.
func (r AppmanReleases) SortByReleaseDate(i, j int) bool {
	return r.Releases[i].Roll < r.Releases[j].Roll
}

// GetLatestRelease returns the tag of the first release in the map (index 0).
// Assumes releases are stored with index 0 being the latest.
// Returns empty string if no releases exist.
func (r AppmanReleases) GetLatestRelease() string {
	return r.Releases[0].Tag
}

// GetAssetsFromTag returns the asset map for a specific release tag.
// It searches through all releases to find the one matching the given tag.
//
// Parameters:
//   - tag: The release tag to look up (e.g., "v1.2.3").
//
// Returns the map of architecture->asset for that release, or an error if the tag is not found.
func (r AppmanReleases) GetAssetsFromTag(tag string) (map[string]AppmanDlAsset, error) {
	for i := range r.Releases {
		if r.Releases[i].Tag == tag {
			return r.Releases[i].Assets, nil
		}
	}

	return map[string]AppmanDlAsset{}, errors.New("could not find tag in release")
}
