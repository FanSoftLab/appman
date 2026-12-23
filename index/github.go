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
	"strconv"
	"strings"
	"time"

	"appman/config"
	"appman/internal/githubutil"
	"appman/internal/helpers"
	"appman/types"
	"github.com/google/go-github/v31/github"
	"golang.org/x/sync/singleflight"
)

// githubHTTPTimeout is the max time for a single GitHub API call.
// Large repos (FreeCAD, etc.) can return huge release payloads — never hang forever.
const githubHTTPTimeout = 20 * time.Second

// sfGroup deduplicates concurrent identical GitHub API requests during bulk operations
// (e.g., appman upgrade checking multiple apps simultaneously).
var sfGroup singleflight.Group

// newGitHubClient returns a go-github client with a bounded HTTP timeout
// and optional authentication via GITHUB_TOKEN / GH_TOKEN / APPMAN_GITHUB_TOKEN.
func newGitHubClient() *github.Client {
	return githubutil.NewClient(githubHTTPTimeout)
}

// withGitHubTimeout ensures the context has a deadline for GitHub API work.
func withGitHubTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, githubHTTPTimeout)
}

func getRelease(releases []*github.RepositoryRelease, tag string) *github.RepositoryRelease {
	for i := range releases {
		if releases[i].GetTagName() == tag {
			return releases[i]
		}
	}

	return nil
}

func getAsset(assets []*github.ReleaseAsset, name string) *github.ReleaseAsset {
	for i := range assets {
		if assets[i].GetName() == name {
			return assets[i]
		}
	}

	return nil
}

// parseGitHubSlug extracts owner and repo from a slug like "owner/repo"
// or a longer path; uses the last two path segments.
func parseGitHubSlug(from string) (owner, repo string, err error) {
	from = strings.Trim(from, "/")
	// Strip common GitHub URL prefixes if a full URL was stored by mistake
	from = strings.TrimPrefix(from, "https://github.com/")
	from = strings.TrimPrefix(from, "http://github.com/")
	parts := strings.Split(from, "/")
	if len(parts) < 2 {
		return "", "", errors.New("invalid GitHub slug: expected owner/repo")
	}
	return parts[len(parts)-2], parts[len(parts)-1], nil
}

// isAppImageAsset returns true if the name looks like an AppImage file.
// Excludes .zsync companions and other non-installable artifacts.
func isAppImageAsset(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	if strings.Contains(lower, ".zsync") {
		return false
	}
	return strings.HasSuffix(lower, ".appimage")
}

// GitHubFetchOptions controls automatic GitHub release selection.
type GitHubFetchOptions struct {
	Slug               string
	PreferredAssetName string
	AssetPattern       []string
	AllowPrerelease    bool
	// Tag, when set, fetches that exact release instead of "latest".
	Tag string
}

// pickBestGitHubAsset chooses the best AppImage asset for automatic updates.
// Preference order:
//  1. Exact match of preferredName
//  2. Same application base name as preferredName (version may differ) + pattern/arch
//  3. Pattern / arch only when preferredName is empty
//
// When preferredName is set, never returns an AppImage from a different app
// (prevents "updated bruno but got another binary" on multi-asset releases).
func pickBestGitHubAsset(assets []*github.ReleaseAsset, preferredName string, pattern []string) *github.ReleaseAsset {
	var appImages []*github.ReleaseAsset
	for _, a := range assets {
		if a == nil || a.Name == nil {
			continue
		}
		if isAppImageAsset(*a.Name) {
			appImages = append(appImages, a)
		}
	}
	if len(appImages) == 0 {
		return nil
	}

	pref := strings.TrimSpace(preferredName)

	// 1. Exact filename match (case-insensitive)
	if pref != "" {
		for _, a := range appImages {
			if strings.EqualFold(*a.Name, pref) {
				return a
			}
		}
	}

	// Restrict to same application when we know the previous asset name.
	candidates := appImages
	if pref != "" {
		var sameApp []*github.ReleaseAsset
		for _, a := range appImages {
			if assetSameApp(*a.Name, pref) {
				sameApp = append(sameApp, a)
			}
		}
		if len(sameApp) == 0 {
			// Missing update is better than installing the wrong application.
			return nil
		}
		candidates = sameApp
	}

	// 2. Full pattern match within same-app candidates
	if len(pattern) > 0 {
		for _, a := range candidates {
			if helpers.MatchAssetPattern(*a.Name, pattern) {
				return a
			}
		}
	}

	// 3. Score candidates: prefer arch match + versioned filename over rolling names
	//    e.g. solidcraft-0.21.0-linux-x86_64.AppImage > solidcraft-linux-x86_64.AppImage
	return highestScoredAsset(candidates, pref)
}

func highestScoredAsset(candidates []*github.ReleaseAsset, preferredName string) *github.ReleaseAsset {
	if len(candidates) == 0 {
		return nil
	}
	prefLower := strings.ToLower(preferredName)
	best := candidates[0]
	bestScore := assetScore(*best.Name, prefLower)
	for _, a := range candidates[1:] {
		s := assetScore(*a.Name, prefLower)
		if s > bestScore {
			best = a
			bestScore = s
		}
	}
	return best
}

func assetScore(name, preferredLower string) int {
	n := strings.ToLower(name)
	score := 0
	if helpers.HasArch(n) {
		score += 50
	}
	if preferredLower != "" && shareArchTokens(preferredLower, n) {
		score += 30
	}
	// Prefer dotted version tokens (0.21.0) over arch digits alone (x86_64)
	base := strings.TrimSuffix(n, ".appimage")
	parts := strings.FieldsFunc(base, func(r rune) bool {
		return r == '-' || r == '_'
	})
	for _, p := range parts {
		if isVersionToken(p) {
			score += 40
			break
		}
	}
	if len(parts) >= 4 {
		score += 10
	}
	return score
}

func isVersionToken(p string) bool {
	// 0.21.0 / v0.21.0 / 1.2.3-beta
	p = strings.TrimPrefix(strings.ToLower(p), "v")
	dots := 0
	digits := 0
	for _, r := range p {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == '.':
			dots++
		case r == '-' || r == '_':
			// ok in prerelease suffix
		default:
			if r < 'a' || r > 'z' {
				return false
			}
		}
	}
	return digits >= 1 && dots >= 1
}

// assetSameApp reports whether candidate belongs to the same app as preferred asset name.
func assetSameApp(candidate, preferred string) bool {
	cBase := assetAppToken(candidate)
	pBase := assetAppToken(preferred)
	if cBase == "" || pBase == "" {
		return false
	}
	if cBase == pBase {
		return true
	}
	if strings.HasPrefix(cBase, pBase) || strings.HasPrefix(pBase, cBase) {
		minLen := len(cBase)
		if len(pBase) < minLen {
			minLen = len(pBase)
		}
		return minLen >= 4
	}
	return false
}

func assetAppToken(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.TrimSuffix(name, ".appimage")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	seps := func(r rune) bool {
		return r == '_' || r == '-' || r == '.' || r == ' '
	}
	for _, part := range strings.FieldsFunc(name, seps) {
		if part == "" || helpers.LooksLikeVersionToken(part) {
			continue
		}
		switch part {
		case "x86_64", "amd64", "x64", "aarch64", "arm64", "armhf", "i386", "i686",
			"linux", "windows", "macos", "darwin", "musl", "glibc", "static", "portable":
			continue
		}
		return part
	}
	return name
}

// shareArchTokens returns true if both names contain a common arch token.
func shareArchTokens(a, b string) bool {
	tokens := []string{"x86_64", "amd64", "aarch64", "arm64", "armhf", "i386", "i686", "x64"}
	for _, t := range tokens {
		if strings.Contains(a, t) && strings.Contains(b, t) {
			return true
		}
	}
	return false
}

// GitHubFetchLatestRelease fetches the latest suitable GitHub release and picks
// the best AppImage asset (exact name → pattern → arch → first).
func GitHubFetchLatestRelease(ctx context.Context, slug, preferredAssetName string) (types.InstallResult, error) {
	return GitHubFetchLatestReleaseOpts(ctx, GitHubFetchOptions{
		Slug:               slug,
		PreferredAssetName: preferredAssetName,
	})
}

// GitHubFetchLatestReleaseOpts is the full-control variant used by the updater.
// Uses GetLatestRelease (one small API call) first — avoids hanging on huge repos
// like FreeCAD that have hundreds of tags/releases.
// Uses singleflight to deduplicate concurrent identical requests.
func GitHubFetchLatestReleaseOpts(ctx context.Context, opts GitHubFetchOptions) (types.InstallResult, error) {
	// The result holds the chosen asset, so everything that affects the choice is
	// part of the key: two apps can come from different assets of one repository.
	sfKey := fmt.Sprintf("%q", []any{opts.Slug, opts.Tag, opts.AllowPrerelease, opts.PreferredAssetName, opts.AssetPattern})
	resCh := sfGroup.DoChan(sfKey, func() (interface{}, error) {
		return ghFetchLatestReleaseOpts(ctx, opts)
	})
	select {
	case res := <-resCh:
		if res.Err != nil {
			return types.InstallResult{}, res.Err
		}
		return res.Val.(types.InstallResult), nil
	case <-ctx.Done():
		return types.InstallResult{}, ctx.Err()
	}
}

func ghFetchLatestReleaseOpts(ctx context.Context, opts GitHubFetchOptions) (types.InstallResult, error) {
	owner, repo, err := parseGitHubSlug(opts.Slug)
	if err != nil {
		return types.InstallResult{}, err
	}

	ctx, cancel := withGitHubTimeout(ctx)
	defer cancel()

	client := newGitHubClient()
	logger.Debugf("Fetching release from %s/%s (tag=%q prerelease=%v)", owner, repo, opts.Tag, opts.AllowPrerelease)

	var release *github.RepositoryRelease

	if opts.Tag != "" {
		rel, _, err := client.Repositories.GetReleaseByTag(ctx, owner, repo, opts.Tag)
		if err != nil {
			// try with/without leading v
			alt := opts.Tag
			if strings.HasPrefix(alt, "v") {
				alt = strings.TrimPrefix(alt, "v")
			} else {
				alt = "v" + alt
			}
			rel, _, err = client.Repositories.GetReleaseByTag(ctx, owner, repo, alt)
			if err != nil {
				return types.InstallResult{}, fmt.Errorf("github release %q: %w", opts.Tag, err)
			}
		}
		release = rel
	}

	if release == nil && !opts.AllowPrerelease {
		// Fast path: single request for the latest stable GitHub Release.
		rel, resp, err := client.Repositories.GetLatestRelease(ctx, owner, repo)
		if err == nil && rel != nil {
			release = rel
		} else if resp != nil && resp.StatusCode == http.StatusNotFound {
			// Repo has no formal "latest" release — fall through to list
			logger.Debugf("GetLatestRelease 404 for %s/%s, trying ListReleases", owner, repo)
		} else if err != nil {
			// Network / rate limit — still try short list before failing
			logger.Debugf("GetLatestRelease failed for %s/%s: %v", owner, repo, err)
		}
	}

	if release == nil {
		// Small page only — never pull the entire release history of large projects.
		releases, _, err := client.Repositories.ListReleases(ctx, owner, repo, &github.ListOptions{PerPage: 10})
		if err != nil {
			return types.InstallResult{}, fmt.Errorf("github list releases: %w", err)
		}
		if len(releases) == 0 {
			return types.InstallResult{}, errors.New("no release found")
		}
		if opts.AllowPrerelease {
			release = releases[0]
		} else {
			for _, r := range releases {
				if r.Prerelease != nil && !*r.Prerelease {
					release = r
					break
				}
			}
			if release == nil {
				return types.InstallResult{}, errors.New("no stable release found (use --pre to allow prereleases)")
			}
		}
	}

	pattern := opts.AssetPattern
	if len(pattern) == 0 && opts.PreferredAssetName != "" {
		pattern = helpers.DeriveAssetPattern(opts.PreferredAssetName)
	}

	asset := pickBestGitHubAsset(release.Assets, opts.PreferredAssetName, pattern)
	if asset == nil {
		if opts.PreferredAssetName != "" {
			return types.InstallResult{}, fmt.Errorf(
				"no AppImage matching previous asset %q in latest release (refusing to install a different app)",
				opts.PreferredAssetName)
		}
		return types.InstallResult{}, errors.New("no AppImage asset found in latest release")
	}

	publishedAt := ""
	if release.PublishedAt != nil {
		publishedAt = release.PublishedAt.String()
	}
	size := "(unknown)"
	if asset.Size != nil {
		size = strconv.Itoa(*asset.Size/1_000_000) + " MB"
	}

	logger.Debugf("Selected asset %s from tag %s", asset.GetName(), release.GetTagName())

	return types.InstallResult{
		Asset: types.AppmanDlAsset{
			Name:     asset.GetName(),
			Download: asset.GetBrowserDownloadURL(),
			Size:     size,
		},
		Version:   release.GetTagName(),
		UpdatedAt: publishedAt,
	}, nil
}

// GitHubSurveyUserReleases fetches releases from a GitHub repository and prompts the user
// to select a release and AppImage asset. It handles the interactive flow:
//  1. Parse the repository slug from options.From (format: "owner/repo")
//  2. Fetch all releases via GitHub API
//  3. Present a fuzzy finder for release selection (defaulting to latest)
//  4. Filter assets to only .AppImage files
//  5. Present a fuzzy finder for asset selection
//  6. User can go back from asset selection to release selection
//
// Parameters:
//   - ctx: Context for the HTTP request.
//   - options: InstallOptions containing the GitHub repo slug in From field.
//   - _unusedConfig: The appman configuration (unused but kept for API consistency).
//
// Returns a InstallResult with the selected asset's name, download URL, and size in MB,
// the selected version tag, the published date, or an error if the repository has no releases,
// no AppImage assets, or the user cancels.
func GitHubSurveyUserReleases(ctx context.Context, options types.InstallOptions, _ config.Store) (types.InstallResult, error) {
	// Non-interactive path: pick latest release + best arch/preferred asset automatically
	// A requested version needs no release prompt either.
	if options.Silent || options.SelectFirst || options.Version != "" {
		return GitHubFetchLatestReleaseOpts(ctx, GitHubFetchOptions{Slug: options.From, Tag: options.Version})
	}

	logger.Debugf("Creating github client")

	client := newGitHubClient()

	owner, repo, err := parseGitHubSlug(options.From)
	if err != nil {
		return types.InstallResult{}, err
	}
	logger.Debugf("Fetching releases from %s/%s", owner, repo)

	ctx, cancel := withGitHubTimeout(ctx)
	defer cancel()

	releases, _, err := client.Repositories.ListReleases(ctx, owner, repo, &github.ListOptions{PerPage: 30})
	if err != nil {
		return types.InstallResult{}, err
	}

	var tags []string
	for k := range releases {
		tags = append(tags, releases[k].GetTagName())
	}

	if len(tags) == 0 {
		return types.InstallResult{}, fmt.Errorf("no releases found for %s/%s", owner, repo)
	}

	// Loop to allow going back from asset selection to release selection
	for {
		releaseUserResponse, err := helpers.InteractiveSurvey(helpers.InteractiveSurveyOptions{
			Classifier: "release",
			Array:      tags,
			Default:    tags[0],
			Options:    options,
			AllowBack:  false, // First step, no back option
		})
		if err != nil {
			return types.InstallResult{}, err
		}

		release := getRelease(releases, releaseUserResponse)
		if release == nil {
			return types.InstallResult{}, errors.New("invalid asset selected")
		}

		var assets []string

		for i := range release.Assets {
			if release.Assets[i].Name == nil {
				continue
			}
			name := *release.Assets[i].Name
			if strings.HasSuffix(strings.ToLower(name), ".appimage") {
				assets = append(assets, name)
			}
		}

		if len(assets) == 0 {
			// No AppImage in this release — offer to pick another release
			fmt.Printf("!  Release %s has no AppImage assets.\n", releaseUserResponse)
			if options.SelectFirst || options.Silent {
				return types.InstallResult{}, fmt.Errorf(
					"release %s has no AppImage assets in %s/%s",
					releaseUserResponse, owner, repo)
			}
			continue // back to release selection
		}

		// Asset selection loop - can go back to release selection
		for {
			assetsUserResponse, err := helpers.InteractiveSurvey(helpers.InteractiveSurveyOptions{
				Classifier: "asset",
				Array:      assets,
				Default:    assets[0],
				Options:    options,
				AllowBack:  true, // Allow going back to release selection
			})
			if err != nil {
				return types.InstallResult{}, err
			}

			// User chose to go back
			if assetsUserResponse == helpers.BackOption {
				break // Break inner loop, continue outer loop (release selection)
			}

			// get the asset from the map, based on the filename
			assetGitHub := getAsset(release.Assets, assetsUserResponse)
			if assetGitHub == nil {
				return types.InstallResult{}, errors.New("selected asset is not in the release")
			}

			// Get the published date from the release
			publishedAt := ""
			if release.PublishedAt != nil {
				publishedAt = release.PublishedAt.String()
			}

			return types.InstallResult{
				Asset: types.AppmanDlAsset{
					Name:     assetGitHub.GetName(),
					Download: assetGitHub.GetBrowserDownloadURL(),
					Size:     strconv.Itoa(assetGitHub.GetSize()/1_000_000) + " MB",
				},
				Version:   releaseUserResponse,
				UpdatedAt: publishedAt,
			}, nil
		}
		// If we reach here, user chose "Back" - loop continues to release selection
	}
}
