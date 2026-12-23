// Package appimage provides functionality for installing, updating, and managing AppImages.
// It handles downloading AppImages from various sources (GitHub releases, Appman index, direct URLs),
// extracting icons and desktop files, creating system integration (desktop entries, symlinks),
// and managing the local AppImage index.
package appimage

import (
	"appman/internal/indexcache"
	"appman/internal/sanitize"
	"bytes"
	"context"
	"debug/elf"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"appman/catalog"
	"appman/config"
	"appman/exceptions"
	"appman/index"
	"appman/internal/helpers"
	"appman/tui"
	"appman/types"
	"github.com/AlecAivazis/survey/v2"
	"github.com/adrg/xdg"
	au "github.com/srevinsaju/appimage-update"
	"golang.org/x/term"
)

const (
	filePermExecutable = 0o700
	dirPermRestricted  = 0o750
	filePermPrivate    = 0o600
)

// findIndexFile finds the index file for the given executable name case-insensitively.
// Returns the full path to the index file if found, or an empty string if not found.
func findIndexFile(indexStore, executable string) (string, error) {
	files, err := os.ReadDir(indexStore)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil // nothing installed yet
	}
	if err != nil {
		return "", err
	}

	target := strings.ToLower(executable) + ".json"
	for _, file := range files {
		if strings.ToLower(file.Name()) == target {
			return filepath.Join(indexStore, file.Name()), nil
		}
	}

	return "", nil
}

// commandExists reports whether command is on PATH.
func commandExists(command string) bool {
	_, err := exec.LookPath(command)
	return err == nil
}

// List returns the installed AppImages with their metadata.
//
// A damaged index file is reported on stderr and skipped, so one bad file
// does not block list, upgrade and export for every other app.
func List(appmanConfig config.Store) ([]AppImage, error) {
	apps, damaged, err := readIndexStore(appmanConfig.IndexStore)
	for _, d := range damaged {
		logger.Warnf("Skipped index file: %v", d)
		fmt.Fprintf(os.Stderr, "%s  Skipped damaged index file: %s\n", tui.Yellow("!"), sanitize.String(d.Error()))
	}
	return apps, err
}

// readIndexStore reads every *.json file in the index store. Files that cannot
// be read are returned in damaged.
func readIndexStore(indexStore string) (apps []AppImage, damaged []error, err error) {
	files, err := os.ReadDir(indexStore)
	if errors.Is(err, os.ErrNotExist) {
		return []AppImage{}, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read index store: %w", err)
	}

	apps = make([]AppImage, 0, len(files))
	for _, file := range files {
		if file.IsDir() || strings.HasPrefix(file.Name(), ".") || filepath.Ext(file.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(indexStore, file.Name()))
		if err != nil {
			damaged = append(damaged, err)
			continue
		}
		var app AppImage
		if err := json.Unmarshal(data, &app); err != nil {
			damaged = append(damaged, fmt.Errorf("%s: %w", file.Name(), err))
			continue
		}
		apps = append(apps, app)
	}
	return apps, damaged, nil
}

// Install downloads and installs an AppImage from the specified source.
// It supports three installation sources:
//   - GitHub releases (options.FromGithub=true): Fetches releases from a GitHub repo slug
//   - Appman index (options.From=""): Uses the Appman AppImage catalog (appman.github.io)
//   - Direct URL (options.From="url" or "file://path"): Downloads from a direct URL or local file
//
// The function handles downloading, thumbnail extraction, desktop file processing,
// system integration (symlinks in ~/.local/bin, desktop entries), and index creation.
//
// Parameters:
//   - ctx: Context for HTTP requests and cancellation.
//   - options: InstallOptions specifying the source, executable name, and behavior flags.
//   - config: The appman configuration containing store paths and integration settings.
//
// Returns an error if download fails, installation fails, or the app is already installed
// (unless UpdateInplace is set).
func Install(ctx context.Context, options types.InstallOptions, config config.Store) (err error) {
	if options.Executable != "" {
		if err := helpers.ValidateAppName(options.Executable); err != nil {
			return err
		}
	}
	for _, dir := range []string{config.LocalStore, config.IndexStore, config.IconStore} {
		if err := os.MkdirAll(dir, dirPermRestricted); err != nil {
			return fmt.Errorf("create store: %w", err)
		}
	}
	cleanupOrphanTempAppImages(config)

	result, sourceIdentifier, sourceSlug, err := fetchAsset(ctx, options, config)
	if err != nil {
		if errors.Is(err, exceptions.ErrAlreadyInstalled) {
			return nil
		}
		return fmt.Errorf("fetch asset: %w", err)
	}
	if result.Asset.Download == "" && result.Asset.Name == "" {
		return errors.New("fetch asset: empty asset (internal error)")
	}

	// Ensure executable name (GitHub-only --from can leave it empty)
	if strings.TrimSpace(options.Executable) == "" {
		if options.Name != "" {
			options.Executable = options.Name
		} else if sourceSlug != "" {
			parts := strings.Split(strings.Trim(sourceSlug, "/"), "/")
			options.Executable = parts[len(parts)-1]
			options.Name = options.Executable
		}
	}
	if strings.TrimSpace(options.Name) == "" {
		options.Name = options.Executable
	}
	if err := helpers.ValidateAppName(options.Executable); err != nil {
		return err
	}

	if err := confirmDownload(options, result.Asset); err != nil {
		return fmt.Errorf("confirm download: %w", err)
	}

	tmpPath, targetAppImagePath, err := prepareTargetPath(options, config, result.Asset)
	if err != nil {
		return fmt.Errorf("prepare target path: %w", err)
	}

	// Every path created below is listed here until the install is complete,
	// so a failure at any step leaves nothing behind.
	created := []string{tmpPath}
	defer func() {
		if err == nil {
			return
		}
		for _, p := range created {
			if p != "" && os.Remove(p) == nil {
				logger.Debugf("Rolled back %s", p)
			}
		}
	}()

	if err := downloadAppImage(ctx, options, result.Asset, tmpPath); err != nil {
		return fmt.Errorf("download appimage: %w", err)
	}

	// Pre-flight: downloaded file must look like a usable AppImage
	if err := validateDownloadedAppImage(tmpPath); err != nil {
		return fmt.Errorf("downloaded file check failed: %w", err)
	}

	// The previous AppImage stays on disk until the new index is written.
	previousPath := ""
	if options.UpdateInplace {
		previousPath = installedPath(config, options.Executable)
	}
	if !helpers.CheckIfFileExists(targetAppImagePath) {
		created = append(created, targetAppImagePath)
	}
	if err := commitAppImage(tmpPath, targetAppImagePath); err != nil {
		return err
	}

	// Link first: the user may refuse to replace a foreign file in ~/.local/bin.
	binFile, err := createBinSymlink(options, config, targetAppImagePath)
	if err != nil {
		return fmt.Errorf("create bin symlink: %w", err)
	}
	if options.UpdateInplace {
		created = nil // the link already points at the new file: keep it
	} else {
		created = append(created, binFile)
	}

	app := buildAppImage(targetAppImagePath, options, sourceIdentifier, sourceSlug, result.Version, result.UpdatedAt)
	// Remember asset filename + pattern so automatic updates pick the same variant/arch
	if result.Asset.Name != "" {
		app.Source.Meta.AssetName = result.Asset.Name
		app.Source.Meta.AssetPattern = helpers.DeriveAssetPattern(result.Asset.Name)
	}
	// If installed from a GitHub release download URL, upgrade source to git.github
	// so future updates use the API instead of a dead direct URL.
	if sourceIdentifier == SourceDirectURL {
		if owner, repo, ok := parseGitHubRepoFromURL(sourceSlug); ok {
			app.Source.Identifier = SourceGitHub
			app.Source.Meta.Slug = owner + "/" + repo
			logger.Debugf("Inferred GitHub source %s/%s from download URL", owner, repo)
		}
	}
	// Desktop integration decision for this install (bulk/silent updates re-use previous choice).
	// ForceIntegrate / SkipIntegrate are set by UpdateInPlace after checking the .desktop
	// still exists — never recreate a file the user deleted.
	if options.ForceIntegrate {
		app.forceIntegrate = true
		app.Integrated = true
	} else if options.SkipIntegrate {
		app.skipIntegratePrompt = true
		app.Integrated = false
		app.DesktopFile = ""
	} else if options.Silent && options.UpdateInplace {
		// Silent update without explicit flags: do not prompt and do not integrate
		app.skipIntegratePrompt = true
		app.Integrated = false
	}
	app.ExtractThumbnail(config.IconStore)
	if !options.UpdateInplace {
		created = append(created, app.IconPath, app.IconPathHicolor)
	}
	err = app.ProcessDesktopFile(config)
	if !options.UpdateInplace && app.DesktopFile != "" {
		created = append(created, app.DesktopFile)
		if ownsMenuEntry(app.Executable) {
			created = append(created, menuEntryPath(app.Executable))
		}
	}
	if err != nil {
		// On inplace update / silent mode, missing .desktop must not destroy the install.
		if options.UpdateInplace || options.SkipIntegrate || options.Silent {
			logger.Warnf("Desktop integration skipped for %s: %v", options.Executable, err)
			tui.BreakPending()
			fmt.Printf("%s  Desktop integration skipped (%s)\n", tui.Yellow("!"), err.Error())
			app.Integrated = false
		} else {
			return fmt.Errorf("process desktop file: %w", err)
		}
	}

	if err := writeIndexFile(app, options, config); err != nil {
		return fmt.Errorf("write index file: %w", err)
	}

	if previousPath != "" && previousPath != targetAppImagePath {
		logger.Debugf("Removing previous AppImage file %s", previousPath)
		_ = os.Remove(previousPath)
	}

	// Quiet during silent/inplace updates — outer update/upgrade prints the summary
	if !options.Silent && !options.UpdateInplace {
		fmt.Printf("%s  %s installed successfully", tui.Green("✓"), tui.Yellow(app.Executable))
		if app.Version != "" {
			fmt.Printf(" (%s)", tui.Green(app.Version))
		}
		fmt.Println()
		fmt.Printf("   Location: %s\n", app.Filepath)
		maybeOfferPersonalCatalog(app, config)
	}

	return nil
}

// maybeOfferPersonalCatalog asks to add a GitHub-sourced app to the personal catalog.
// Only GitHub installs are offered (not direct URL / local file / official catalog-only).
func maybeOfferPersonalCatalog(app *AppImage, cfg config.Store) {
	if app == nil {
		return
	}
	// Display / index name
	name := strings.TrimSpace(app.Executable)
	if name == "" && app.Source.Meta.Slug != "" {
		parts := strings.Split(app.Source.Meta.Slug, "/")
		name = parts[len(parts)-1]
	}
	if name == "" {
		return
	}

	// Personal catalog: GitHub only
	if app.Source.Identifier != SourceGitHub {
		return
	}
	slug := strings.TrimSpace(app.Source.Meta.Slug)
	if slug == "" || strings.Count(slug, "/") != 1 {
		return
	}

	m, err := catalog.NewManager(cfg.LocalStore)
	if err != nil {
		return
	}
	s, err := m.Settings()
	if err != nil || !s.PersonalEnabled {
		return
	}
	if catalog.PersonalContains(m.Paths, name) {
		return
	}

	fmt.Printf("%s  Add %s to your personal app catalog? [y/N] ", tui.Blue("?"), tui.Yellow(name))
	var line string
	_, _ = fmt.Scanln(&line)
	line = strings.TrimSpace(strings.ToLower(line))
	if line != "y" && line != "yes" {
		return
	}

	entry := catalog.Entry{
		ID:         name,
		Name:       name,
		Executable: name,
		Version:    app.Version,
		Integrated: app.Integrated,
		Source:     catalog.Source{Type: "github", Slug: slug},
	}
	_ = catalog.EnrichEntryFromGitHub(context.Background(), &entry)
	if err := catalog.PersonalAdd(m.Paths, entry); err != nil {
		fmt.Printf("%s  Could not update personal catalog: %s\n", tui.Yellow("!"), err.Error())
		return
	}
	fmt.Printf("%s  Added %s (GitHub %s) to personal catalog\n", tui.Green("✓"), tui.Yellow(name), tui.Blue(slug))
}

// maybeOfferRemoveFromPersonalCatalog asks to remove an app from the personal catalog.
// Works for all sources if the app exists in the personal catalog.
func maybeOfferRemoveFromPersonalCatalog(app *AppImage, cfg config.Store, options types.RemoveOptions) {
	if app == nil {
		return
	}
	name := strings.TrimSpace(app.Executable)
	if name == "" {
		return
	}

	m, err := catalog.NewManager(cfg.LocalStore)
	if err != nil {
		return
	}
	s, err := m.Settings()
	if err != nil || !s.PersonalEnabled {
		return
	}
	if !catalog.PersonalContains(m.Paths, name) {
		return
	}

	// Skip prompt if --yes or --silent flag is set
	if options.Yes || options.Silent {
		return
	}

	fmt.Printf("%s  Remove %s from your personal app catalog? [y/N] ", tui.Blue("?"), tui.Yellow(name))
	var line string
	_, _ = fmt.Scanln(&line)
	line = strings.TrimSpace(strings.ToLower(line))
	if line != "y" && line != "yes" {
		return
	}

	if err := catalog.PersonalRemove(m.Paths, name); err != nil {
		fmt.Printf("%s  Could not update personal catalog: %s\n", tui.Yellow("!"), err.Error())
		return
	}
	fmt.Printf("%s  Removed %s from personal catalog\n", tui.Green("✓"), tui.Yellow(name))
}

func fetchAsset(ctx context.Context, options types.InstallOptions, config config.Store) (types.InstallResult, string, string, error) {
	result := types.InstallResult{}
	var err error

	sourceIdentifier := ""
	sourceSlug := ""

	indexFile, err := findIndexFile(config.IndexStore, options.Executable)
	if err != nil {
		return result, sourceIdentifier, sourceSlug, fmt.Errorf("find index file: %w", err)
	}

	if indexFile != "" && !options.UpdateInplace {
		fmt.Printf("%s  %s is already installed.\n   Use %s to update it, or %s to reinstall.\n",
			tui.Blue("ℹ"), tui.Yellow(options.Executable),
			tui.Yellow("appman update "+options.Executable),
			tui.Yellow("appman install --update "+options.Executable))
		return result, sourceIdentifier, sourceSlug, exceptions.ErrAlreadyInstalled
	}

	if options.RemovePreviousVersions {
		if err := Remove(options.ToRemoveOptions(), config); err != nil {
			return result, sourceIdentifier, sourceSlug, fmt.Errorf("remove previous versions: %w", err)
		}
	}

	switch {
	case options.FromGithub:
		result, err = index.GitHubSurveyUserReleases(ctx, options, config)
		sourceSlug = options.From
		sourceIdentifier = SourceGitHub
	case options.From == "":
		// 1) Personal / remote user catalogs (if enabled)
		if m, merr := catalog.NewManager(config.LocalStore); merr == nil {
			if st, serr := m.Settings(); serr == nil {
				if resolved, ok := catalog.Resolve(m.Paths, st, options.Name); ok {
					h := catalog.ToInstallHints(resolved.Entry)
					fmt.Printf("%s  Found in catalog %s\n", tui.Blue("ℹ"), tui.Yellow(resolved.Catalog))
					if h.Executable != "" {
						options.Executable = h.Executable
						options.Name = h.Name
					}
					if h.FromGithub {
						options.FromGithub = true
						options.From = h.From
						result, err = index.GitHubSurveyUserReleases(ctx, options, config)
						sourceSlug = h.From
						sourceIdentifier = SourceGitHub
						break
					}
					if h.From != "" {
						options.From = h.From
						result.Asset, sourceSlug, err = prepareDirectURLAsset(options, h.From)
						sourceIdentifier = SourceDirectURL
						result.Version = firstNonEmpty(options.Version, h.Version)
						break
					}
					// type catalog → fall through to official by name
					options.Name = h.Name
				} else if !st.OfficialEnabled {
					// No user-catalog hit and official disabled
					if !st.AnyEnabled() {
						return result, sourceIdentifier, sourceSlug, fmt.Errorf("%s", catalog.NoCatalogsMessage())
					}
					return result, sourceIdentifier, sourceSlug, fmt.Errorf(
						"%q not found in enabled catalogs (official catalog is disabled)\n   Enable: appman catalog enable official\n   Or: appman install --github -f owner/repo %s",
						options.Name, options.Name)
				}
			}
		}

		// 2) Official AppImage catalog
		if m, merr := catalog.NewManager(config.LocalStore); merr == nil {
			if st, serr := m.Settings(); serr == nil && !st.OfficialEnabled {
				return result, sourceIdentifier, sourceSlug, fmt.Errorf(
					"official catalog is disabled and %q was not found in personal/remote catalogs",
					options.Name)
			}
		}
		sourceIdentifier = SourceAppmanIndex
		sourceSlug = options.Name
		result, err = index.AppmanSurveyUserReleases(ctx, options, config)
		if err != nil {
			// Catalog core.json missing — try GitHub link from index.min.json
			if gh := lookupCatalogGitHubSlug(ctx, options.Name, config); gh != "" {
				fmt.Printf("%s  Catalog has no install candidate — trying GitHub %s\n",
					tui.Blue("ℹ"), tui.Yellow(gh))
				options.FromGithub = true
				options.From = gh
				result, err = index.GitHubSurveyUserReleases(ctx, options, config)
				if err == nil {
					sourceIdentifier = SourceGitHub
					sourceSlug = gh
				}
			}
		}
	default:
		fromTrim := strings.TrimSpace(options.From)
		if strings.HasPrefix(fromTrim, "-") {
			return result, sourceIdentifier, sourceSlug, fmt.Errorf(
				"%q looks like a flag, not a URL — example: appman install --github -f owner/repo <appname>",
				options.From)
		}
		sourceIdentifier = SourceDirectURL
		sourceSlug = options.From
		result.Asset, sourceSlug, err = prepareDirectURLAsset(options, sourceSlug)
		// Preserve version/updated-at when the caller already knows them (e.g. fallback update)
		if options.Version != "" {
			result.Version = options.Version
		}
		if options.UpdatedAt != "" {
			result.UpdatedAt = options.UpdatedAt
		}
	}

	if err != nil {
		return result, sourceIdentifier, sourceSlug, fmt.Errorf("fetch asset: %w", err)
	}

	return result, sourceIdentifier, sourceSlug, nil
}

func prepareDirectURLAsset(options types.InstallOptions, sourceSlug string) (types.AppmanDlAsset, string, error) {
	sourceSlug = strings.TrimSpace(sourceSlug)
	if sourceSlug == "" {
		return types.AppmanDlAsset{}, "", fmt.Errorf("empty download URL or path")
	}

	// Local path → file:// URL
	if !strings.Contains(sourceSlug, "://") && helpers.CheckIfFileExists(sourceSlug) {
		absPath, err := filepath.Abs(sourceSlug)
		if err != nil {
			return types.AppmanDlAsset{}, sourceSlug, err
		}
		sourceSlug = "file://" + absPath
	}

	// Filename for storage: from URL/path basename
	fileName := path.Base(sourceSlug)
	if i := strings.Index(fileName, "?"); i >= 0 {
		fileName = fileName[:i]
	}
	fileName = strings.TrimPrefix(fileName, "file://")
	if fileName == "" || fileName == "." || fileName == "/" {
		fileName = options.Executable
		if fileName == "" {
			fileName = options.Name
		}
		if fileName == "" {
			fileName = "download"
		}
		if !strings.HasSuffix(strings.ToLower(fileName), ".appimage") {
			fileName += ".AppImage"
		}
	}

	asset := types.AppmanDlAsset{
		Name:     fileName,
		Download: sourceSlug,
		Size:     "(unknown)",
	}
	return asset, sourceSlug, nil
}

func confirmDownload(options types.InstallOptions, asset types.AppmanDlAsset) error {
	if options.Silent {
		return nil
	}

	fmt.Printf("%s  Ready to download %s (%s)\n", tui.Blue("↓"), tui.Green(asset.Name), tui.Yellow(asset.Size))

	confirmDownload := false
	confirmDownloadPrompt := &survey.Confirm{Message: "Proceed with download?"}

	if err := helpers.AskOne(confirmDownloadPrompt, &confirmDownload); err != nil {
		return fmt.Errorf("ask confirm: %w", err)
	}

	if !confirmDownload {
		return exceptions.ErrUserAborted
	}

	return nil
}

// prepareTargetPath creates an empty temporary file for the download and
// returns it with the final path. Both are in LocalStore, so the final rename
// is atomic.
func prepareTargetPath(options types.InstallOptions, config config.Store, asset types.AppmanDlAsset) (tmpPath, finalPath string, err error) {
	store, err := filepath.Abs(config.LocalStore)
	if err != nil {
		return "", "", fmt.Errorf("abs path: %w", err)
	}

	finalPath = filepath.Join(store, asset.GetBaseName())
	// Different projects can publish the same file name ("app-x86_64.AppImage").
	apps, _, err := readIndexStore(config.IndexStore)
	if err != nil {
		return "", "", err
	}
	for i := range apps {
		if filepath.Clean(apps[i].Filepath) == finalPath && !strings.EqualFold(apps[i].Executable, options.Executable) {
			finalPath = filepath.Join(store, options.Executable+"-"+asset.GetBaseName())
			break
		}
	}

	file, err := os.CreateTemp(store, tempPrefix+"*.AppImage")
	if err != nil {
		return "", "", fmt.Errorf("create temporary file: %w", err)
	}
	if err := file.Close(); err != nil {
		return "", "", fmt.Errorf("create temporary file: %w", err)
	}

	logger.Debugf("Target file path %s", finalPath)

	return file.Name(), finalPath, nil
}

const (
	tempPrefix = ".appman-"
	// orphanAge protects downloads that another appman process (such as the
	// daemon) is still writing.
	orphanAge = time.Hour
)

// legacyTempName matches temporary files of older appman versions. Do not
// loosen it: "temp*.AppImage" also matches real apps such as "tempo.AppImage".
var legacyTempName = regexp.MustCompile(`^temp[0-9]{6,}\.AppImage$`)

// cleanupOrphanTempAppImages removes temporary files left by interrupted runs.
func cleanupOrphanTempAppImages(cfg config.Store) {
	files, err := os.ReadDir(cfg.LocalStore)
	if err != nil {
		return
	}
	for _, f := range files {
		name := f.Name()
		isTemp := strings.HasPrefix(name, tempPrefix) && strings.HasSuffix(name, ".AppImage")
		if !isTemp && !legacyTempName.MatchString(name) {
			continue
		}
		info, err := f.Info()
		if err != nil || !info.Mode().IsRegular() || time.Since(info.ModTime()) < orphanAge {
			continue
		}
		if err := os.Remove(filepath.Join(cfg.LocalStore, name)); err == nil {
			logger.Debugf("Removed orphan temp AppImage: %s", name)
		}
	}
}

// validateDownloadedAppImage performs cheap checks before replacing an installed app.
// Fails early so a bad download never wipes the previous installation metadata.
func validateDownloadedAppImage(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat: %w", err)
	}
	if st.Size() < 1024 {
		return fmt.Errorf("file too small (%d bytes) — not a valid AppImage", st.Size())
	}
	// ELF magic (AppImages are ELF)
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer func() { _ = f.Close() }()
	magic := make([]byte, 4)
	if _, err := io.ReadFull(f, magic); err != nil {
		return fmt.Errorf("read magic: %w", err)
	}
	if magic[0] != 0x7f || magic[1] != 'E' || magic[2] != 'L' || magic[3] != 'F' {
		return fmt.Errorf("not an ELF/AppImage (bad magic)")
	}
	return nil
}

func downloadAppImage(ctx context.Context, options types.InstallOptions, asset types.AppmanDlAsset, targetPath string) error {
	logger.Debugf("Connecting to %s", asset.Download)

	if strings.HasPrefix(asset.Download, "file://") {
		logger.Debug("file:// protocol detected, copying the file")

		sourceFile := strings.Replace(asset.Download, "file://", "", 1)
		if _, err := helpers.CopyFile(sourceFile, targetPath); err != nil {
			return fmt.Errorf("copy file: %w", err)
		}
		return nil
	}

	if strings.HasPrefix(strings.ToLower(asset.Download), "http://") {
		tui.BreakPending()
		fmt.Printf("%s  Unencrypted download (http): the file can be changed on the way\n", tui.Yellow("!"))
	}

	return tui.DownloadFileWithProgressBar(ctx, asset.Download, targetPath, options.Executable)
}

// installedPath returns the AppImage path recorded for executable, or "".
func installedPath(cfg config.Store, executable string) string {
	app, err := loadAppFromIndex(types.Options{Executable: executable}, cfg)
	if err != nil || app.Filepath == "" {
		return ""
	}
	abs, err := filepath.Abs(app.Filepath)
	if err != nil {
		return ""
	}
	return abs
}

// commitAppImage moves a checked download to its final path. The rename
// replaces an existing file atomically: there is no moment without a usable
// AppImage, and a running app keeps its open file.
func commitAppImage(tmpPath, finalPath string) error {
	if err := os.Chmod(tmpPath, filePermExecutable); err != nil { //nolint:gosec // G302: AppImage files must be executable
		return fmt.Errorf("chmod: %w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return fmt.Errorf("move AppImage into place: %w", err)
	}
	return nil
}

func buildAppImage(filepath string, options types.InstallOptions, sourceIdentifier, sourceSlug, version, updatedAt string) *AppImage {
	now := helpers.NowRFC3339()
	if updatedAt == "" {
		updatedAt = now
	}

	// Get file size
	fileInfo, _ := os.Stat(filepath)
	size := "(unknown)"
	if fileInfo != nil {
		size = formatBytes(fileInfo.Size())
	}

	// Seed history with the install event
	history := []UpdateEntry{{
		Version:   version,
		UpdatedAt: updatedAt,
		Size:      size,
		Action:    HistoryActionInstall,
	}}

	app := &AppImage{
		Filepath:      filepath,
		Executable:    options.Executable,
		Version:       version,
		UpdatedAt:     updatedAt,
		InstalledAt:   now,
		Size:          size,
		UpdateHistory: history,
	}
	app.Source = Source{
		Identifier: sourceIdentifier,
		Meta: SourceMetadata{
			Slug:      sourceSlug,
			CrawledOn: helpers.NowRFC3339(),
		},
	}

	return app
}

// formatBytes formats bytes into human-readable string.
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func writeIndexFile(app *AppImage, options types.InstallOptions, config config.Store) error {
	indexBytes, err := json.Marshal(*app)
	if err != nil {
		return fmt.Errorf("marshal index: %w", err)
	}

	indexFile := path.Join(config.IndexStore, options.Executable) + ".json"
	logger.Debugf("Writing JSON index to %s", indexFile)

	return helpers.WriteFileAtomic(indexFile, indexBytes, filePermPrivate)
}

// createBinSymlink links ~/.local/bin/<executable> to the AppImage and returns
// the link path.
func createBinSymlink(options types.InstallOptions, config config.Store, targetAppImagePath string) (string, error) {
	binDir := binDirPath()
	binFile := path.Join(binDir, options.Executable)
	if binFile == targetAppImagePath {
		return "", nil // LocalStore is ~/.local/bin and the file already has this name
	}

	if err := os.MkdirAll(binDir, dirPermRestricted); err != nil {
		return "", fmt.Errorf("create bin dir: %w", err)
	}

	if err := handleExistingBinPath(binFile, targetAppImagePath, config, options); err != nil {
		return "", fmt.Errorf("handle existing symlink: %w", err)
	}

	if !slices.Contains(filepath.SplitList(os.Getenv("PATH")), binDir) {
		logger.Warnf("The app %s are installed in '%s' which is not on PATH.", options.Executable, binDir)
		logger.Warnf("Consider adding this directory to PATH. See https://linuxize.com/post/how-to-add-directory-to-path-in-linux/")
	}

	logger.Debugf("Creating symlink to %s", binFile)

	return binFile, os.Symlink(targetAppImagePath, binFile)
}

func binDirPath() string {
	return path.Join(xdg.Home, ".local", "bin")
}

// linkPointsInto reports whether link is a symlink to a file below dir.
// It also works when the target no longer exists.
func linkPointsInto(link, dir string) bool {
	target, err := os.Readlink(link)
	if err != nil {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(link); err == nil {
		target = resolved
	} else if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(link), target)
	}
	return helpers.IsWithin(dir, target)
}

// handleExistingBinPath resolves conflicts at ~/.local/bin/<executable>.
// Appman-managed links are replaced silently. Foreign links/files prompt the user
// (unless Silent, then error). On confirmation the old path is removed.
func handleExistingBinPath(binFile, newTarget string, config config.Store, options types.InstallOptions) error {
	info, err := os.Lstat(binFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	current := binFile
	isLink := info.Mode()&os.ModeSymlink != 0
	if isLink {
		if dest, e := os.Readlink(binFile); e == nil {
			current = dest
		}
		if abs, e := filepath.EvalSymlinks(binFile); e == nil {
			current = abs
		}
	}

	if linkPointsInto(binFile, config.LocalStore) {
		logger.Debugf("%s points into appman store (%s) — replacing", binFile, current)
		return removeBinPath(binFile)
	}

	if filepath.Clean(current) == filepath.Clean(newTarget) {
		return removeBinPath(binFile)
	}

	kind := "file"
	if isLink {
		kind = "symlink"
	}

	fmt.Printf("\n%s  %s already exists as a %s\n", tui.Yellow("!"), tui.Yellow(binFile), kind)
	fmt.Printf("   Current target: %s\n", current)
	fmt.Printf("   New target:     %s\n", newTarget)

	if options.Silent {
		return fmt.Errorf("%s already exists (use interactive install to replace, or remove it manually)", binFile)
	}

	replace := false
	prompt := &survey.Confirm{
		Message: "Replace with the new appman link?",
		Default: false,
	}
	if err := helpers.AskOne(prompt, &replace); err != nil {
		return err
	}
	if !replace {
		return exceptions.ErrUserAborted
	}

	return removeBinPath(binFile)
}

func removeBinPath(binFile string) error {
	if err := os.Remove(binFile); err != nil {
		logger.Debugf("os.Remove %s: %v — trying unlink", binFile, err)
		if err2 := syscall.Unlink(binFile); err2 != nil {
			return fmt.Errorf("remove %s: %w", binFile, err)
		}
	}
	return nil
}

// Upgrade checks for and applies updates to all installed AppImages.
// It iterates through all installed applications and attempts to update each one.
// Apps that are already up-to-date are skipped. Results are printed to stdout.
//
// Parameters:
//   - config: The appman configuration containing store paths.
//   - silent: If true, suppresses interactive prompts (uses default selections).
//
// Returns a slice of successfully updated app executable names, and any error
// encountered during the process (individual app failures are logged but don't stop the process).
func Upgrade(ctx context.Context, config config.Store, silent bool, dryRun bool) ([]string, error) {
	cleanupOrphanTempAppImages(config)
	apps, err := List(config)

	updatedApps := []string{}
	failedApps := []string{}
	availableApps := []string{} // dry run only
	upToDate, unchecked := 0, 0

	if err != nil {
		return updatedApps, fmt.Errorf("list apps: %w", err)
	}

	// Bulk update is always non-interactive (apt-like).
	silent = true

	sort.Slice(apps, func(i, j int) bool {
		return strings.ToLower(apps[i].Executable) < strings.ToLower(apps[j].Executable)
	})

	// Name column width from the data, so long names never push the status column.
	nameW := 8
	for i := range apps {
		nameW = max(nameW, tui.VisibleWidth(apps[i].Executable))
	}
	nameW = min(nameW, 24)
	const verW = 20
	const statusW = 10 // "up to date"

	// row prints one line: "  icon name  status  version".
	// Status comes before the version so it stays in one column even for "old → new".
	row := func(icon, name, status, ver string) {
		fmt.Printf("  %s %s  %s  %s\n",
			icon,
			tui.PadRight(tui.Bold(tui.Truncate(sanitize.String(name), nameW)), nameW),
			tui.PadRight(status, statusW),
			ver,
		)
	}

	total := len(apps)
	meta := tui.StripANSI(tui.Count(total, "app"))
	if dryRun {
		meta += " · dry run"
	}
	tui.Section("Checking for updates", meta)

	// Phase 1: check every app in parallel. Checks are network-bound and
	// independent; downloads stay sequential in phase 2 so output stays readable.
	checks := checkAllUpdates(ctx, apps, config)

	for i := range apps {
		name := apps[i].Executable
		ver := sanitize.String(apps[i].Version)
		if ver == "" {
			ver = "—"
		}
		chk := checks[i]
		options := types.Options{
			Name:       name,
			Executable: name,
			Silent:     silent,
		}

		if dryRun {
			switch {
			case errors.Is(chk.err, errCannotCheck):
				row(tui.Dim("·"), name, tui.Dim("no check"), tui.Dim(tui.Truncate(ver, verW)+"  no source to query without downloading"))
				unchecked++
			case chk.err != nil:
				row(tui.Red("✗"), name, tui.Red("failed"), tui.Dim(tui.Truncate(ver, verW)))
				printUpgradeError(chk.err)
				failedApps = append(failedApps, name)
			case chk.newVer == "":
				row(tui.Dim("·"), name, tui.Dim("up to date"), tui.Dim(tui.Truncate(ver, verW)))
				upToDate++
			default:
				row(tui.Cyan("↑"), name, tui.Cyan("available"),
					tui.Dim(tui.Truncate(ver, verW)+" → ")+tui.Cyan(tui.Truncate(sanitize.String(chk.newVer), verW)))
				availableApps = append(availableApps, name)
			}
			continue
		}

		// For GitHub and catalog sources the check is the same one update() runs
		// first, so its result is final unless a newer version exists.
		if chk.definitive {
			if chk.err != nil {
				row(tui.Red("✗"), name, tui.Red("failed"), tui.Dim(tui.Truncate(ver, verW)))
				printUpgradeError(chk.err)
				failedApps = append(failedApps, name)
				continue
			}
			if chk.newVer == "" {
				row(tui.Dim("·"), name, tui.Dim("up to date"), tui.Dim(tui.Truncate(ver, verW)))
				upToDate++
				continue
			}
		}

		// Pending row without newline: the result replaces it.
		// Downloads print below; on update they are erased and one result line is drawn.
		tui.ResetEphemeralLines()
		fmt.Printf("  %s %s  %s",
			tui.Dim("…"),
			tui.PadRight(tui.Bold(tui.Truncate(sanitize.String(name), nameW)), nameW),
			tui.Dim("updating"),
		)
		tui.BeginPending()

		var app *AppImage
		if chk.definitive && chk.asset != nil {
			// The check above already found the asset: do not ask the server again.
			app, err = applySourceUpdate(ctx, options, config, chk.app, chk.asset, chk.assetVer)
		} else {
			app, err = update(ctx, options, config)
		}
		finishPendingRow()

		// Ctrl+C during a download stops the whole run, not one app.
		if errors.Is(err, exceptions.ErrInterrupt) || ctx.Err() != nil {
			fmt.Println()
			return updatedApps, exceptions.ErrInterrupt
		}

		switch {
		case err != nil && errors.Is(err, exceptions.ErrUpToDate):
			row(tui.Dim("·"), name, tui.Dim("up to date"), tui.Dim(tui.Truncate(ver, verW)))
			upToDate++
		case err != nil:
			row(tui.Red("✗"), name, tui.Red("failed"), tui.Dim(tui.Truncate(ver, verW)))
			printUpgradeError(err)
			failedApps = append(failedApps, name)
		default:
			newVer := ""
			if app != nil {
				newVer = sanitize.String(app.Version)
			}
			verShown := tui.Green(tui.Truncate(ver, verW))
			if newVer != "" && newVer != ver {
				verShown = tui.Dim(tui.Truncate(ver, verW)) + tui.Dim(" → ") + tui.Green(tui.Truncate(newVer, verW))
			}
			row(tui.Green("✓"), name, tui.Green("updated"), verShown)
			updatedApps = append(updatedApps, name)
		}
	}

	icon := tui.Green("✓")
	if len(failedApps) > 0 {
		icon = tui.Yellow("!")
	}
	if dryRun {
		text := fmt.Sprintf("%s available · %s up to date · %s",
			tui.Bold(fmt.Sprint(len(availableApps))), tui.Bold(fmt.Sprint(upToDate)), tui.Failed(len(failedApps)))
		if unchecked > 0 {
			text += fmt.Sprintf(" · %s not checked", tui.Bold(fmt.Sprint(unchecked)))
		}
		tui.Summary(icon, text)
		if len(availableApps) > 0 {
			tui.Hint("Install:", "appman upgrade")
		}
		fmt.Println()
		return nil, nil
	}
	tui.Summary(icon, fmt.Sprintf("%s updated · %s up to date · %s",
		tui.Bold(fmt.Sprint(len(updatedApps))), tui.Bold(fmt.Sprint(upToDate)), tui.Failed(len(failedApps))))
	if len(failedApps) > 0 {
		fmt.Printf("  %s %s\n", tui.Dim("Failed:"), sanitize.String(strings.Join(failedApps, ", ")))
		tui.Hint("Retry:", "appman update <appname>")
	}
	fmt.Println()

	return updatedApps, nil
}

// errCannotCheck means the app can only be updated by AppImageUpdate/zsync,
// which downloads while it checks, so a dry run cannot ask for the version.
var errCannotCheck = errors.New("no source to check without downloading")

// updateCheck is the result of checking one app for updates.
type updateCheck struct {
	newVer     string // "" when up to date
	err        error
	definitive bool // source is GitHub or catalog: update() would run the same check

	// Set when a newer version exists.
	app      *AppImage
	asset    *types.AppmanDlAsset
	assetVer string
}

// upgradeCheckWorkers bounds parallel update checks: enough to hide network
// latency, few enough to stay polite to GitHub and the catalog mirror.
const upgradeCheckWorkers = 8

// checkAllUpdates checks all apps in parallel and returns results in input order.
// On a terminal it shows a "Checking n/total" counter while it works.
func checkAllUpdates(ctx context.Context, apps []AppImage, cfg config.Store) []updateCheck {
	results := make([]updateCheck, len(apps))
	showProgress := term.IsTerminal(int(os.Stdout.Fd()))

	var (
		mu   sync.Mutex
		done int
	)
	progress := func() {
		if showProgress {
			fmt.Printf("\r\033[2K  %s", tui.Dim(fmt.Sprintf("Checking %d/%d…", done, len(apps))))
		}
	}
	progress()

	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < min(upgradeCheckWorkers, len(apps)); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				opts := types.Options{Name: apps[i].Executable, Executable: apps[i].Executable, Silent: true}
				results[i] = checkUpdateSource(ctx, opts, cfg)
				mu.Lock()
				done++
				progress()
				mu.Unlock()
			}
		}()
	}
	for i := range apps {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	if showProgress {
		fmt.Print("\r\033[2K")
	}
	return results
}

// checkUpdateSource reports the newer version for one installed app without
// downloading anything ("" when up to date), and whether the app has a GitHub
// or catalog source, where update() runs exactly this check first.
func checkUpdateSource(ctx context.Context, options types.Options, cfg config.Store) (chk updateCheck) {
	app, err := loadAppFromIndex(options, cfg)
	if err != nil {
		return updateCheck{err: err}
	}
	if app.Executable == "" {
		return updateCheck{err: fmt.Errorf("%s is not installed", options.Executable)}
	}
	normalizeSourceMetadata(app)

	switch app.Source.Identifier {
	case SourceGitHub, SourceAppmanIndex:
		chk.definitive = true
	case SourceDirectURL:
		if _, _, ok := parseGitHubRepoFromURL(app.Source.Meta.Slug); !ok {
			return updateCheck{err: errCannotCheck}
		}
	default:
		if hasUpd, _ := checkIfUpdateInformationExists(app.Filepath); hasUpd {
			return updateCheck{err: errCannotCheck}
		}
	}

	asset, ver, err := checkForNewerVersion(ctx, app, options, cfg)
	if err != nil {
		chk.err = err
		return chk
	}
	if asset == nil {
		return chk
	}
	chk.app, chk.asset, chk.assetVer = app, asset, ver
	chk.newVer = ver
	if chk.newVer == "" {
		chk.newVer = asset.Name
	}
	return chk
}

// printUpgradeError prints an error under its row, wrapped and indented.
func printUpgradeError(err error) {
	for _, line := range tui.Wrap(sanitize.String(err.Error()), tui.TermWidth()-6) {
		fmt.Printf("    %s\n", tui.Dim(line))
	}
}

// finishPendingRow prepares the line for an Upgrade result row.
//   - Nothing printed: erase the pending row in place.
//   - Only download lines printed: erase them and the pending row above them.
//   - Other output broke the row: keep everything (the row labels that output)
//     and print the result below.
func finishPendingRow() {
	if tui.EndPending() {
		tui.ResetEphemeralLines()
		fmt.Print("\r")
		return
	}
	if tui.ClearEphemeralOutput() > 0 {
		fmt.Print("\033[1A")
	}
	fmt.Print("\r\033[2K")
}

// Update updates one installed app and prints the result.
func Update(ctx context.Context, options types.Options, config config.Store) error {
	app, err := update(ctx, options, config)
	if err != nil {
		if errors.Is(err, exceptions.ErrUpToDate) {
			fmt.Printf("%s  %s is already up to date.\n", tui.Green("✓"), tui.Yellow(options.Executable))
			return nil
		}

		return err
	}

	fmt.Printf("%s  Updated %s → %s\n", tui.Green("✓"), tui.Yellow(app.Executable), tui.Green(app.Filepath))
	if app.Version != "" {
		fmt.Printf("   Version: %s\n", tui.Green(app.Version))
	}

	return nil
}

// RemoveAndInstall removes an existing AppImage and reinstalls it from the specified source.
// This is used as a fallback when an AppImage lacks embedded update information,
// particularly for GitHub releases and Appman index installations where version verification
// isn't possible via the AppImageUpdate mechanism.
//
// Parameters:
//   - ctx: Context for HTTP requests and cancellation.
//   - options: InstallOptions for the new installation.
//   - config: The appman configuration containing store paths.
//   - app: Pointer to the currently installed AppImage to be replaced.
//
// Returns the newly installed AppImage pointer, or an error if removal or installation fails.
func RemoveAndInstall(ctx context.Context, options types.InstallOptions, config config.Store, app *AppImage) (*AppImage, error) {
	// Snapshot index so we can restore metadata if reinstall fails after Remove.
	indexPath := path.Join(config.IndexStore, app.Executable) + ".json"
	var indexBackup []byte
	if b, err := os.ReadFile(indexPath); err == nil {
		indexBackup = b
	}
	oldFile := app.Filepath

	err := Remove(types.RemoveOptions{Executable: app.Executable, Silent: true}, config)
	if err != nil {
		return nil, err
	}

	err = Install(ctx, options, config)
	if err != nil {
		// Best-effort: restore index JSON so the app is still visible to list/repair
		if len(indexBackup) > 0 {
			_ = os.MkdirAll(config.IndexStore, 0o755)
			_ = helpers.WriteFileAtomic(indexPath, indexBackup, filePermPrivate)
		}
		return nil, fmt.Errorf("reinstall failed after removal: %w\n   Previous file was: %s\n   Restore: appman install %s",
			err, oldFile, app.Executable)
	}

	// after installing, we need to resolve the name of the new app and reload from index
	binDir := binDirPath()
	binFile := path.Join(binDir, app.Executable)
	app.Filepath, err = filepath.EvalSymlinks(binFile)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve symlink to %s: %w", binDir, err)
	}

	// Reload the app from index to get updated version info
	return loadAppFromIndex(types.Options{Executable: app.Executable}, config)
}

// UpdateInPlace downloads a new AppImage and atomically replaces the existing one.
// It downloads to a temporary file, then renames it over the old AppImage,
// preserving the same filename. This avoids breaking symlinks and desktop entries.
// After install, the previous Source metadata and UpdateHistory are restored so
// subsequent updates still know where the app came from (e.g. GitHub slug).
// Integration preference from the previous install is re-applied without prompting.
//
// Parameters:
//   - ctx: Context for HTTP requests and cancellation.
//   - options: InstallOptions for the update (UpdateInplace will be forced to true).
//   - config: The appman configuration containing store paths.
//   - app: Pointer to the currently installed AppImage to be updated.
//
// Returns the updated AppImage pointer, or an error if download or replacement fails.
func UpdateInPlace(ctx context.Context, options types.InstallOptions, config config.Store, app *AppImage) (*AppImage, error) {
	options.UpdateInplace = true

	// Preserve source, history and integration choice before Install overwrites the index
	prevSource := app.Source
	prevHistory := app.UpdateHistory
	prevInstalledAt := app.InstalledAt
	desktopFileExists := app.DesktopFile != "" && helpers.CheckIfFileExists(app.DesktopFile)
	prevIntegrated := app.Integrated && desktopFileExists

	// Re-apply previous integration choice (apt-like: no re-prompt on upgrade)
	if prevIntegrated {
		options.ForceIntegrate = true
		options.SkipIntegrate = false
	} else {
		// Not integrated (or user deleted .desktop) — never recreate on update
		options.SkipIntegrate = true
		options.ForceIntegrate = false
	}

	beforeSnap := *app
	expectedVer := options.Version

	err := Install(ctx, options, config)
	if err != nil {
		return nil, err
	}

	// after installing, we need to resolve the name of the new app and reload from index
	binDir := binDirPath()
	binFile := path.Join(binDir, app.Executable)
	app.Filepath, err = filepath.EvalSymlinks(binFile)
	if err != nil {
		logger.Warnf("Failed to resolve symlink to %s. E: %s", binFile, err)
		logger.Infof("Found existing corrupted installation for %s. Overwriting...", app.Executable)
	}

	// Reload the app from index to get updated version info
	updated, err := loadAppFromIndex(types.Options{Executable: app.Executable}, config)
	if err != nil || updated == nil {
		return updated, err
	}

	// Guarantee version is recorded when Install left it empty
	if expectedVer != "" && updated.Version == "" {
		updated.Version = expectedVer
	}
	if err := validateUpdateApplied(&beforeSnap, updated, expectedVer); err != nil {
		return updated, err
	}

	// Restore original source so future updates still know the GitHub slug / index name
	if prevSource.Identifier != "" {
		updated.Source = prevSource
	}
	// History is a chronological log of the version AFTER each action:
	//   install → {v1, install}; update → {v2, update}
	// Install() may have written a fresh "install" entry for the new version — discard that
	// and append a proper "update" event onto the cleaned previous history instead.
	updated.UpdateHistory = appendHistoryUpdate(normalizeHistoryEntries(prevHistory), updated.Version, updated.UpdatedAt, updated.Size)
	if prevInstalledAt != "" {
		updated.InstalledAt = prevInstalledAt
	}
	// Never re-enable integration if the user had removed the .desktop file
	if prevIntegrated {
		updated.Integrated = true
	} else {
		updated.Integrated = false
		updated.DesktopFile = ""
	}
	// Restore GitHub/catalog source profile (Install may have set DirectURL)
	if prevSource.Identifier != "" {
		updated.Source.Identifier = prevSource.Identifier
		if prevSource.Meta.Slug != "" {
			updated.Source.Meta.Slug = prevSource.Meta.Slug
		}
	}
	// Prefer newly downloaded asset name; keep pattern tokens in sync
	if updated.Source.Meta.AssetName == "" && options.From != "" {
		updated.Source.Meta.AssetName = path.Base(options.From)
	}
	if updated.Source.Meta.AssetName != "" {
		updated.Source.Meta.AssetPattern = helpers.DeriveAssetPattern(updated.Source.Meta.AssetName)
	} else if len(prevSource.Meta.AssetPattern) > 0 {
		updated.Source.Meta.AssetPattern = prevSource.Meta.AssetPattern
		updated.Source.Meta.AssetName = prevSource.Meta.AssetName
	}

	// Persist restored metadata - critical for future updates to work correctly
	if err := writeIndexFile(updated, types.InstallOptions{Executable: updated.Executable}, config); err != nil {
		return nil, fmt.Errorf("failed to persist restored source metadata: %w", err)
	}

	return updated, nil
}

// validateUpdateApplied checks that an update actually replaced the install
// with a usable file and (when expected) a newer version.
func validateUpdateApplied(before *AppImage, after *AppImage, expectedVersion string) error {
	if after == nil {
		return fmt.Errorf("update validation failed: app record missing after update")
	}
	if after.Filepath == "" {
		return fmt.Errorf("update validation failed: empty install path")
	}
	fi, err := os.Stat(after.Filepath)
	if err != nil {
		return fmt.Errorf("update validation failed: file missing at %s: %w", after.Filepath, err)
	}
	if fi.Size() < 1024 {
		return fmt.Errorf("update validation failed: file too small (%d bytes) — corrupt download?", fi.Size())
	}
	if expectedVersion != "" {
		if after.Version == "" {
			after.Version = expectedVersion
		} else if helpers.CompareVersions(after.Version, expectedVersion) < 0 {
			return fmt.Errorf("update validation failed: recorded version %s is older than expected %s",
				after.Version, expectedVersion)
		}
	}
	if before != nil && expectedVersion != "" && before.Version != "" {
		// We expected an upgrade: recorded version must not stay on the old tag
		if helpers.CompareVersions(before.Version, expectedVersion) < 0 {
			if helpers.CompareVersions(after.Version, before.Version) == 0 &&
				strings.EqualFold(strings.TrimSpace(after.Version), strings.TrimSpace(before.Version)) {
				return fmt.Errorf("update validation failed: still at %s after update to %s",
					before.Version, expectedVersion)
			}
		}
	}
	return nil
}

func update(ctx context.Context, options types.Options, config config.Store) (*AppImage, error) {
	logger.Debugf("Bootstrapping updater for %s", options.Name)

	app, err := loadAppFromIndex(options, config)
	if err != nil {
		return nil, err
	}
	if app == nil || app.Executable == "" {
		return nil, fmt.Errorf("%s is not installed — install with: appman install %s", options.Executable, options.Executable)
	}

	// Normalize broken / incomplete source metadata before updating
	normalizeSourceMetadata(app)

	// Priority:
	//  1. Source-based check (GitHub / catalog) — avoids hanging zsync, updates Version field
	//  2. AppImageUpdate/zsync when .upd_info exists (unless --no-au) — only for non-GitHub sources
	//     or when source check couldn't run
	//  3. Direct URL → no auto-update (unless GitHub repo can be inferred)

	// For GitHub/catalog sources, ALWAYS check the source API first.
	// This avoids zsync picking up prereleases or wrong channels when the user
	// has a stable version and only wants stable updates.
	var sourceChecked bool
	if app.Source.Identifier == SourceGitHub || app.Source.Identifier == SourceAppmanIndex {
		asset, ver, cerr := checkForNewerVersion(ctx, app, options, config)
		sourceChecked = true
		if cerr == nil && asset != nil {
			logger.Debugf("Source reports newer version for %s (%s) — using source update", app.Executable, ver)
			return applySourceUpdate(ctx, options, config, app, asset, ver)
		}
		// No newer version found via source API (respecting --pre flag).
		// For GitHub/catalog apps, do NOT fall back to zsync — the embedded
		// update info may point to a different channel (e.g., prereleases).
		// Only use zsync if explicitly requested via --use-au.
		if !options.UseAppImageUpdate {
			if cerr != nil {
				// Offline or rate limited is not "up to date".
				return app, fmt.Errorf("check for updates: %w", cerr)
			}
			logger.Debugf("No newer version via source for %s — skipping zsync (use --with-au to force)", app.Executable)
			return app, exceptions.ErrUpToDate
		}
	}

	// For non-GitHub sources, or when --use-au is explicitly set, try zsync
	hasUpdInfo, err := checkIfUpdateInformationExists(app.Filepath)
	if err != nil {
		logger.Warnf("failed to check update info: %v", err)
		hasUpdInfo = false
	}

	tryZsync := hasUpdInfo && !options.NoAppImageUpdate
	if options.UseAppImageUpdate && hasUpdInfo {
		tryZsync = true
	}

	if tryZsync {
		logger.Debugf("Trying AppImageUpdate/zsync for %s", app.Executable)
		updated, zerr := handleAppImageUpdate(ctx, options, config, app)
		if zerr == nil || errors.Is(zerr, exceptions.ErrUpToDate) {
			return updated, zerr
		}
		logger.Warnf("AppImageUpdate failed (%s); falling back to source update", zerr.Error())
		// reload app in case partial state
		if reloaded, lerr := loadAppFromIndex(options, config); lerr == nil && reloaded != nil {
			app = reloaded
			normalizeSourceMetadata(app)
		}
	}

	// If source wasn't checked yet (non-GitHub source), do it now as final fallback
	if !sourceChecked {
		return handleFallbackUpdate(ctx, options, config, app)
	}

	return app, exceptions.ErrUpToDate
}

// normalizeSourceMetadata fixes incomplete or legacy source records so updates
// can resolve the correct channel (GitHub slug, asset pattern, etc.).
func normalizeSourceMetadata(app *AppImage) {
	if app == nil {
		return
	}
	// Infer GitHub owner/repo from a download URL stored as slug
	if app.Source.Identifier == SourceDirectURL || app.Source.Identifier == "" {
		slug := app.Source.Meta.Slug
		if slug == "" {
			slug = app.Source.Meta.URL
		}
		if owner, repo, ok := parseGitHubRepoFromURL(slug); ok {
			app.Source.Identifier = SourceGitHub
			app.Source.Meta.Slug = owner + "/" + repo
		}
	}
	// If slug looks like owner/repo but identifier missing, treat as GitHub
	if app.Source.Identifier == "" && strings.Count(app.Source.Meta.Slug, "/") == 1 &&
		!strings.Contains(app.Source.Meta.Slug, "://") {
		app.Source.Identifier = SourceGitHub
	}
	// Empty identifier + non-URL slug → catalog
	if app.Source.Identifier == "" && app.Source.Meta.Slug != "" && !strings.Contains(app.Source.Meta.Slug, "://") {
		app.Source.Identifier = SourceAppmanIndex
	}
	// Derive asset pattern from asset name when missing
	if len(app.Source.Meta.AssetPattern) == 0 && app.Source.Meta.AssetName != "" {
		app.Source.Meta.AssetPattern = helpers.DeriveAssetPattern(app.Source.Meta.AssetName)
	}
	// Asset name from filepath basename as last resort
	if app.Source.Meta.AssetName == "" && app.Filepath != "" {
		base := path.Base(app.Filepath)
		if strings.HasSuffix(strings.ToLower(base), ".appimage") {
			app.Source.Meta.AssetName = base
			app.Source.Meta.AssetPattern = helpers.DeriveAssetPattern(base)
		}
	}
}

// parseGitHubRepoFromURL extracts owner/repo from common GitHub URL shapes.
func parseGitHubRepoFromURL(raw string) (owner, repo string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", false
	}
	// github.com/owner/repo/...
	for _, prefix := range []string{
		"https://github.com/",
		"http://github.com/",
		"https://www.github.com/",
		"http://www.github.com/",
	} {
		if strings.HasPrefix(raw, prefix) {
			rest := strings.TrimPrefix(raw, prefix)
			parts := strings.Split(rest, "/")
			if len(parts) >= 2 && parts[0] != "" && parts[1] != "" {
				return parts[0], parts[1], true
			}
		}
	}
	// Already owner/repo
	if strings.Count(raw, "/") == 1 && !strings.Contains(raw, "://") {
		parts := strings.Split(raw, "/")
		if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
			return parts[0], parts[1], true
		}
	}
	return "", "", false
}

func loadAppFromIndex(options types.Options, config config.Store) (*AppImage, error) {
	indexFile, err := findIndexFile(config.IndexStore, options.Executable)
	if err != nil {
		return nil, fmt.Errorf("find index file: %w", err)
	}

	if indexFile == "" {
		return nil, fmt.Errorf("%s is not installed — install with: appman install %s", options.Executable, options.Executable)
	}

	logger.Debugf("Checking if %s exists", indexFile)

	logger.Debugf("Unmarshalling JSON from %s", indexFile)
	indexFile = filepath.Clean(indexFile)

	indexBytes, err := os.ReadFile(indexFile)
	if err != nil {
		return nil, fmt.Errorf("read index file: %w", err)
	}

	app := &AppImage{}
	if err := json.Unmarshal(indexBytes, app); err != nil {
		return nil, fmt.Errorf("unmarshal index: %w", err)
	}

	return app, nil
}

// handleFallbackUpdate checks the install source and updates when it has a
// newer version.
func handleFallbackUpdate(ctx context.Context, options types.Options, cfg config.Store, app *AppImage) (*AppImage, error) {
	asset, version, err := checkForNewerVersion(ctx, app, options, cfg)
	if err != nil {
		return app, err
	}
	if asset == nil {
		return app, exceptions.ErrUpToDate
	}
	return applySourceUpdate(ctx, options, cfg, app, asset, version)
}

// applySourceUpdate installs an asset found by checkForNewerVersion.
func applySourceUpdate(ctx context.Context, options types.Options, cfg config.Store, app *AppImage, asset *types.AppmanDlAsset, version string) (*AppImage, error) {
	// Refuse to install an asset that clearly belongs to a different application.
	if asset.Name != "" && app.Executable != "" &&
		!assetBelongsToExecutable(asset.Name, app.Executable) &&
		!sameAssetFamily(asset.Name, app.Source.Meta.AssetName) {
		return app, fmt.Errorf(
			"update for %s selected asset %q which does not match this app — aborted",
			app.Executable, asset.Name)
	}

	installOptions := buildInstallOptionsFromAsset(app, options, asset, version)
	if options.ForceRemove {
		return RemoveAndInstall(ctx, installOptions, cfg, app)
	}
	return UpdateInPlace(ctx, installOptions, cfg, app)
}

// sameAssetFamily reports whether two asset names start with the same word.
// The app name can differ from the file name: neovim ships "nvim-linux-x86_64.appimage".
func sameAssetFamily(a, b string) bool {
	first := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		if i := strings.IndexAny(s, "_-. "); i >= 0 {
			s = s[:i]
		}
		return s
	}
	return first(a) != "" && first(a) == first(b)
}

// assetBelongsToExecutable reports whether an asset filename is for this executable.
func assetBelongsToExecutable(assetName, executable string) bool {
	a := strings.ToLower(strings.TrimSpace(assetName))
	e := strings.ToLower(strings.TrimSpace(executable))
	if a == "" || e == "" {
		return true
	}
	a = strings.TrimSuffix(a, ".appimage")
	// Direct containment of executable name (common: bruno_1.2.3_x86_64.AppImage)
	if strings.Contains(a, e) {
		return true
	}
	// Leading token match
	seps := func(r rune) bool { return r == '_' || r == '-' || r == '.' || r == ' ' }
	parts := strings.FieldsFunc(a, seps)
	if len(parts) > 0 && (parts[0] == e || strings.HasPrefix(parts[0], e) || strings.HasPrefix(e, parts[0])) {
		if len(parts[0]) >= 4 || parts[0] == e {
			return true
		}
	}
	return false
}

// checkForNewerVersion checks if a newer version is available for the app.
// Returns the latest asset, its version, and any error.
func checkForNewerVersion(ctx context.Context, app *AppImage, options types.Options, cfg config.Store) (*types.AppmanDlAsset, string, error) {
	switch app.Source.Identifier {
	case SourceGitHub:
		return checkGitHubForNewerVersion(ctx, app, options)
	case SourceAppmanIndex:
		return checkAppmanIndexForNewerVersion(ctx, app, options, cfg)
	case SourceDirectURL:
		// Try to recover: if URL is a GitHub release asset, switch channel
		if owner, repo, ok := parseGitHubRepoFromURL(app.Source.Meta.Slug); ok {
			app.Source.Identifier = SourceGitHub
			app.Source.Meta.Slug = owner + "/" + repo
			return checkGitHubForNewerVersion(ctx, app, options)
		}
		logger.Warnf("%s was installed from a direct URL; automatic updates are not available. "+
			"Reinstall from the catalog or GitHub (appman install --github --from owner/repo %s)",
			app.Executable, app.Executable)
		return nil, "", nil
	default:
		// Unknown source: try catalog by executable name as best effort
		return checkAppmanIndexForNewerVersion(ctx, app, options, cfg)
	}
}

// checkGitHubForNewerVersion fetches the latest release from GitHub and compares versions.
// Asset selection: exact AssetName → AssetPattern → arch → first AppImage.
func checkGitHubForNewerVersion(ctx context.Context, app *AppImage, options types.Options) (*types.AppmanDlAsset, string, error) {
	slug := app.Source.Meta.Slug
	if slug == "" {
		return nil, "", fmt.Errorf("GitHub source requires slug (owner/repo) in metadata")
	}

	preferred := app.Source.Meta.AssetName
	if preferred == "" {
		// Use AssetPattern for matching if available, fallback to executable name
		if len(app.Source.Meta.AssetPattern) > 0 {
			preferred = "" // Let GitHubFetchLatestReleaseOpts use pattern only
		} else {
			// Last resort: guess based on executable name
			preferred = app.Executable + ".AppImage"
		}
	}
	logger.Debugf("Checking GitHub releases for %s (%s)", app.Executable, slug)
	result, err := index.GitHubFetchLatestReleaseOpts(ctx, index.GitHubFetchOptions{
		Slug:               slug,
		PreferredAssetName: preferred,
		AssetPattern:       app.Source.Meta.AssetPattern,
		AllowPrerelease:    options.AllowPrerelease,
	})
	if err != nil {
		if errors.Is(err, exceptions.ErrNoReleaseFound) || errors.Is(err, exceptions.ErrSilenceRequested) {
			return nil, "", nil
		}
		if strings.Contains(err.Error(), "no release") || strings.Contains(err.Error(), "no AppImage") ||
			strings.Contains(err.Error(), "no stable release") {
			return nil, "", err
		}
		return nil, "", err
	}

	if !helpers.IsNewer(app.Version, result.Version, app.UpdatedAt, result.UpdatedAt, options.Force) {
		return nil, "", nil
	}

	logger.Debugf("Update available for %s: %s → %s (%s)", app.Executable, app.Version, result.Version, result.Asset.Name)
	return &result.Asset, result.Version, nil
}

// checkAppmanIndexForNewerVersion fetches the latest release from Appman index and compares versions.
func checkAppmanIndexForNewerVersion(ctx context.Context, app *AppImage, options types.Options, cfg config.Store) (*types.AppmanDlAsset, string, error) {
	name := app.Executable
	if app.Source.Meta.Slug != "" && !strings.Contains(app.Source.Meta.Slug, "/") &&
		!strings.Contains(app.Source.Meta.Slug, "://") {
		name = app.Source.Meta.Slug
	}

	result, err := index.AppmanSurveyUserReleases(ctx, types.InstallOptions{
		Name:        name,
		Executable:  app.Executable,
		Silent:      true,
		SelectFirst: true,
		DoNotFilter: options.DoNotFilter,
	}, cfg)
	if err != nil {
		if errors.Is(err, exceptions.ErrNoReleaseFound) || errors.Is(err, exceptions.ErrSilenceRequested) {
			return nil, "", nil
		}
		return nil, "", err
	}

	// Prefer asset matching stored pattern / name when multiple exist after SelectFirst
	// (SelectFirst already returns one asset; pattern is best-effort for future improvements)

	if !helpers.IsNewer(app.Version, result.Version, app.UpdatedAt, result.UpdatedAt, options.Force) {
		return nil, "", nil
	}

	logger.Debugf("Update available for %s: %s → %s (%s)", app.Executable, app.Version, result.Version, result.Asset.Name)
	return &result.Asset, result.Version, nil
}

// buildInstallOptionsFromAsset creates install options from a specific asset.
// FromGithub is always false because From is already a direct download URL —
// treating a download URL as a GitHub owner/repo slug causes 404 errors.
func buildInstallOptionsFromAsset(app *AppImage, options types.Options, asset *types.AppmanDlAsset, version string) types.InstallOptions {
	opts := types.InstallOptions{
		Name:       app.Executable,
		From:       asset.Download,
		Executable: strings.Trim(app.Executable, " "),
		FromGithub: false, // From is a direct download URL, not a repo slug
		Silent:     options.Silent,
		Version:    version,
	}
	// Preserve integration only if the .desktop file still exists (user may have deleted it)
	if app.Integrated && app.DesktopFile != "" && helpers.CheckIfFileExists(app.DesktopFile) {
		opts.ForceIntegrate = true
	} else {
		opts.SkipIntegrate = true
		opts.ForceIntegrate = false
	}
	return opts
}

func handleAppImageUpdate(ctx context.Context, _ types.Options, config config.Store, app *AppImage) (*AppImage, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	logger.Debugf("Creating new updater instance from %s", app.Filepath)
	// AppImageUpdate prints its own progress.
	tui.BreakPending()

	oldPath := app.Filepath
	type zsyncOut struct {
		path string
		err  error
	}
	done := make(chan struct{})
	ch := make(chan zsyncOut, 1)
	go func() {
		select {
		case <-done:
			return
		default:
		}
		updater, err := au.NewUpdaterFor(oldPath)
		if err != nil {
			select {
			case ch <- zsyncOut{err: err}:
			case <-done:
			}
			return
		}
		logger.Debugf("Checking for updates")
		hasUpdates, err := updater.Lookup()
		if err != nil {
			select {
			case ch <- zsyncOut{err: err}:
			case <-done:
			}
			return
		}
		if !hasUpdates {
			select {
			case ch <- zsyncOut{err: exceptions.ErrUpToDate}:
			case <-done:
			}
			return
		}
		logger.Debugf("Downloading updates for %s", app.Executable)
		newFileName, err := updater.Download()
		if err != nil {
			select {
			case ch <- zsyncOut{err: fmt.Errorf("download update: %w", err)}:
			case <-done:
			}
			return
		}
		select {
		case ch <- zsyncOut{path: newFileName}:
		case <-done:
		}
	}()

	timeout := 90 * time.Second
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	var newFileName string
	select {
	case <-ctx.Done():
		close(done)
		return app, fmt.Errorf("AppImageUpdate cancelled — try: appman update %s --no-au", app.Executable)
	case <-timer.C:
		close(done)
		return app, fmt.Errorf("AppImageUpdate timed out after %s — try: appman update %s --no-au", timeout, app.Executable)
	case out := <-ch:
		if out.err != nil {
			return app, out.err
		}
		newFileName = out.path
	}

	fmt.Print("\n")
	app.Filepath = newFileName
	app.UpdatedAt = helpers.NowRFC3339()
	// zsync often leaves Version unchanged — refresh from GitHub when possible
	refreshVersionFromSource(app)

	// Keep ~/.local/bin/<executable> pointing at the updated file (zsync may write a new path).
	if _, err := createBinSymlink(types.InstallOptions{Executable: app.Executable, Silent: true}, config, newFileName); err != nil {
		logger.Warnf("Failed to refresh bin symlink after zsync: %v", err)
	}

	// Get new file size
	fileInfo, _ := os.Stat(app.Filepath)
	if fileInfo != nil {
		app.Size = formatBytes(fileInfo.Size())
	}

	desktopFileExists := app.DesktopFile != "" && helpers.CheckIfFileExists(app.DesktopFile)
	wasIntegrated := app.Integrated && desktopFileExists
	_ = os.Remove(app.IconPath)
	_ = os.Remove(app.DesktopFile)
	app.ExtractThumbnail(config.IconStore)
	if wasIntegrated {
		app.forceIntegrate = true
		app.Integrated = true
	} else {
		app.skipIntegratePrompt = true
		app.Integrated = false
	}
	if err := app.ProcessDesktopFile(config); err != nil {
		logger.Warnf("Desktop integration skipped after zsync for %s: %v", app.Executable, err)
		tui.BreakPending()
		fmt.Printf("%s  Desktop integration skipped (%s)\n", tui.Yellow("!"), err.Error())
		app.Integrated = false
	}

	// Record history when version is known
	app.UpdateHistory = appendHistoryUpdate(normalizeHistoryEntries(app.UpdateHistory), app.Version, app.UpdatedAt, app.Size)

	if err := validateUpdateApplied(nil, app, app.Version); err != nil {
		return app, err
	}
	if err := writeIndexFile(app, types.InstallOptions{Executable: app.Executable}, config); err != nil {
		return app, fmt.Errorf("write index: %w", err)
	}
	// zsync writes the new version next to the old one when the name changes.
	if filepath.Clean(oldPath) != filepath.Clean(newFileName) && helpers.IsWithin(config.LocalStore, oldPath) {
		_ = os.Remove(oldPath)
	}
	return app, nil
}

// appendHistoryUpdate appends an "update" event for the version that is now installed.
// Skips the entry if the last history event is already the same version with action update.
func appendHistoryUpdate(history []UpdateEntry, version, updatedAt, size string) []UpdateEntry {
	if version == "" {
		return history
	}
	if updatedAt == "" {
		updatedAt = helpers.NowRFC3339()
	}
	if len(history) > 0 {
		last := history[len(history)-1]
		if last.Version == version && last.Action == HistoryActionUpdate {
			return history
		}
		// Avoid "install X" + "update X" for the same version (e.g. reinstall noise)
		if last.Version == version && last.Action == HistoryActionInstall {
			return history
		}
	}
	return append(history, UpdateEntry{
		Version:   version,
		UpdatedAt: updatedAt,
		Size:      size,
		Action:    HistoryActionUpdate,
	})
}

// refreshVersionFromSource updates app.Version from GitHub latest release when possible.
func refreshVersionFromSource(app *AppImage) {
	if app == nil || app.Source.Identifier != SourceGitHub {
		return
	}
	slug := strings.TrimSpace(app.Source.Meta.Slug)
	if slug == "" || strings.Count(slug, "/") != 1 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	result, err := index.GitHubFetchLatestReleaseOpts(ctx, index.GitHubFetchOptions{
		Slug:               slug,
		PreferredAssetName: app.Source.Meta.AssetName,
		AssetPattern:       app.Source.Meta.AssetPattern,
	})
	if err != nil || result.Version == "" {
		return
	}
	if app.Version != result.Version {
		logger.Debugf("Refreshed version for %s: %s → %s", app.Executable, app.Version, result.Version)
		app.Version = result.Version
	}
	if result.UpdatedAt != "" {
		app.UpdatedAt = result.UpdatedAt
	}
}

// checkIfUpdateInformationExists checks if the appimage contains Update Information
// adapted directly from https://github.com/AppImageCrafters/appimage-update
func checkIfUpdateInformationExists(f string) (bool, error) {
	elfFile, err := elf.Open(f)
	if err != nil {
		return false, fmt.Errorf("unable to open target %q: %w", f, err)
	}
	defer func() { _ = elfFile.Close() }()

	// Section returns nil when the binary has no such section.
	updInfo := elfFile.Section(".upd_info")
	if updInfo == nil {
		return false, nil
	}

	sectionData, err := updInfo.Data()
	if err != nil {
		return false, nil //nolint:nilerr // unreadable update information means there is none to use
	}

	return bytes.IndexByte(sectionData, 0) > 0, nil
}

// Remove uninstalls an AppImage and cleans up all associated system integration.
// It removes:
//   - The AppImage file (unless RemoveInPlace is true and NewFilepath matches)
//   - Icon thumbnails (both local and hicolor theme symlinks)
//   - Desktop file and application menu entry
//   - Symlink in ~/.local/bin
//   - Index JSON file
//
// A progress bar is displayed during the removal process.
//
// Parameters:
//   - options: RemoveOptions specifying the executable name and optional inplace update paths.
//   - config: The appman configuration containing store paths.
//
// Returns an error if the index entry cannot be read or a file cannot be
// deleted. In that case the index entry stays, so the removal can be repeated.
func Remove(options types.RemoveOptions, config config.Store) error {
	app := &AppImage{}

	indexFile, err := findIndexFile(config.IndexStore, options.Executable)
	if err != nil {
		return fmt.Errorf("find index file: %w", err)
	}

	if indexFile == "" {
		fmt.Printf("%s is not installed \n", tui.Yellow(options.Executable))
		return nil
	}

	logger.Debugf("Checking if %s exists", indexFile)

	bar := tui.NewProgressBar(7, "r")

	logger.Debugf("Unmarshalling JSON from %s", indexFile)

	// Validate index file path to prevent path traversal (G304)
	indexFile = filepath.Clean(indexFile)

	indexBytes, err := os.ReadFile(indexFile)
	if err != nil {
		return fmt.Errorf("read index file: %w", err)
	}

	_ = bar.Add(1)

	err = json.Unmarshal(indexBytes, app)
	if err != nil {
		return fmt.Errorf("unmarshal index: %w", err)
	}

	var errs []error

	if app.IconPath != "" {
		logger.Debugf("Removing thumbnail, %s", app.IconPath)
		errs = append(errs, removeFile(app.IconPath))
	}

	_ = bar.Add(1)

	if app.IconPathHicolor != "" {
		logger.Debugf("Removing symlink to hicolor theme, %s", app.IconPathHicolor)
		errs = append(errs, removeFile(app.IconPathHicolor))
	}

	_ = bar.Add(1)

	// The index lookup ignores case, so use the recorded name, not the typed one.
	executable := firstNonEmpty(app.Executable, options.Executable)

	// The entry can exist even when the index does not name a desktop file.
	logger.Debugf("Removing desktop file, %s", app.DesktopFile)
	errs = append(errs, removeMenuEntry(executable), removeFile(app.DesktopFile))

	_ = bar.Add(1)

	if helpers.ValidateAppName(executable) == nil {
		binFile := path.Join(binDirPath(), executable)
		if linkPointsInto(binFile, config.LocalStore) {
			errs = append(errs, removeFile(binFile))
		}
	}

	_ = bar.Add(1)

	// the appimage file name hasn't changed over time
	// so we can remove it in place
	if !options.RemoveInPlace || options.NewFilepath != app.Filepath {
		logger.Debugf("Removing appimage, %s", app.Filepath)
		errs = append(errs, removeFile(app.Filepath))
	} else {
		logger.Debugf("Old appimage has the same filename as the new appimage. Skipping removal.")
	}

	_ = bar.Add(1)

	if err := errors.Join(errs...); err != nil {
		_ = bar.Finish()
		fmt.Print("\n")
		return fmt.Errorf("remove %s: %w", executable, err)
	}

	logger.Debugf("Removing index file, %s", indexFile)
	if err := removeFile(indexFile); err != nil {
		return fmt.Errorf("remove index file: %w", err)
	}
	_ = bar.Add(1)

	_ = bar.Finish()
	fmt.Print("\n")

	// Suppress progress noise when removal is part of an inplace update
	if !options.RemoveInPlace {
		fmt.Printf("%s  %s removed successfully (including update history)\n", tui.Green("✓"), tui.Yellow(app.Executable))
	}

	// Offer to remove from personal catalog (only for non-inplace removals)
	if !options.RemoveInPlace {
		maybeOfferRemoveFromPersonalCatalog(app, config, options)
	}

	logger.Debugf("Removing all files completed successfully")

	return bar.Finish()
}

// HistoryEvent is a single history row used by the history command.
type HistoryEvent struct {
	App       string
	Version   string
	UpdatedAt string
	Size      string
	Action    string
}

// CollectHistory gathers history events from installed apps.
// If appName is non-empty, only that app is included.
// Events are sorted newest-first by UpdatedAt (best-effort parse).
//
// UpdateHistory is treated as a complete log of versions after each action
// (install / update). Synthetic "current version" rows are only added when
// history is empty but the app still has a version (legacy indexes).
// Duplicate (version + action) rows are collapsed; a bogus "update" of the
// same version as a prior "install" at the same moment is dropped.
func CollectHistory(config config.Store, appName string) ([]HistoryEvent, error) {
	apps, err := List(config)
	if err != nil {
		return nil, err
	}

	var events []HistoryEvent
	for _, app := range apps {
		if appName != "" && !strings.EqualFold(app.Executable, appName) {
			continue
		}

		normalized := normalizeHistoryEntries(app.UpdateHistory)

		// Legacy index: no history but has a version — show install once
		if len(normalized) == 0 && app.Version != "" {
			normalized = []UpdateEntry{{
				Version:   app.Version,
				UpdatedAt: firstNonEmpty(app.InstalledAt, app.UpdatedAt),
				Size:      app.Size,
				Action:    HistoryActionInstall,
			}}
		}

		// If current version is newer than last history entry, append it as update
		// (covers zsync path that forgot to record, without inventing duplicates)
		if app.Version != "" && len(normalized) > 0 {
			last := normalized[len(normalized)-1]
			if last.Version != app.Version {
				normalized = append(normalized, UpdateEntry{
					Version:   app.Version,
					UpdatedAt: app.UpdatedAt,
					Size:      app.Size,
					Action:    HistoryActionUpdate,
				})
			}
		}

		for _, h := range normalized {
			action := h.Action
			if action == "" {
				action = HistoryActionUpdate
			}
			events = append(events, HistoryEvent{
				App:       app.Executable,
				Version:   h.Version,
				UpdatedAt: h.UpdatedAt,
				Size:      h.Size,
				Action:    action,
			})
		}
	}

	// Sort newest first
	sort.SliceStable(events, func(i, j int) bool {
		ti := parseFlexibleTime(events[i].UpdatedAt)
		tj := parseFlexibleTime(events[j].UpdatedAt)
		if !ti.IsZero() && !tj.IsZero() {
			return ti.After(tj)
		}
		return events[i].UpdatedAt > events[j].UpdatedAt
	})

	return events, nil
}

// normalizeHistoryEntries cleans legacy / buggy history:
//   - drops "update" that duplicates the same version as a previous "install"
//     with the same (or empty) timestamp
//   - collapses consecutive identical (version, action) pairs
func normalizeHistoryEntries(in []UpdateEntry) []UpdateEntry {
	if len(in) == 0 {
		return nil
	}
	var out []UpdateEntry
	for _, e := range in {
		action := e.Action
		if action == "" {
			action = HistoryActionUpdate
		}
		e.Action = action

		if len(out) > 0 {
			prev := out[len(out)-1]
			// install v1 + update v1 at same time → keep only install
			if prev.Version == e.Version &&
				prev.Action == HistoryActionInstall &&
				e.Action == HistoryActionUpdate &&
				sameHistoryMoment(prev.UpdatedAt, e.UpdatedAt) {
				continue
			}
			// exact duplicate
			if prev.Version == e.Version && prev.Action == e.Action &&
				sameHistoryMoment(prev.UpdatedAt, e.UpdatedAt) {
				continue
			}
		}
		out = append(out, e)
	}
	return out
}

func sameHistoryMoment(a, b string) bool {
	if a == b {
		return true
	}
	ta := parseFlexibleTime(a)
	tb := parseFlexibleTime(b)
	if ta.IsZero() || tb.IsZero() {
		return false
	}
	// Same minute is enough — install+bogus update were written together
	return ta.Truncate(time.Minute).Equal(tb.Truncate(time.Minute))
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func parseFlexibleTime(s string) time.Time {
	return helpers.ParseFlexibleTime(s)
}

// lookupCatalogGitHubSlug finds a GitHub owner/repo for an app name from index.min.json.
func lookupCatalogGitHubSlug(ctx context.Context, name string, cfg config.Store) string {
	name = strings.TrimSpace(strings.ToLower(name))
	if name == "" || cfg.MirrorRoot == "" {
		return ""
	}
	data, err := indexcache.Fetch(ctx, cfg.MirrorRoot)
	if err != nil {
		return ""
	}
	var entries []struct {
		Name  string `json:"name"`
		Links []struct {
			Type string `json:"type"`
			URL  string `json:"url"`
		} `json:"links"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return ""
	}
	sanitize.Struct(&entries)
	for _, e := range entries {
		if strings.ToLower(e.Name) != name {
			continue
		}
		for _, l := range e.Links {
			if strings.EqualFold(l.Type, "GitHub") && l.URL != "" {
				u := strings.TrimPrefix(l.URL, "https://github.com/")
				u = strings.TrimPrefix(u, "http://github.com/")
				u = strings.Trim(u, "/")
				parts := strings.Split(u, "/")
				if len(parts) >= 2 {
					return parts[0] + "/" + parts[1]
				}
				if strings.Count(u, "/") == 1 {
					return u
				}
			}
		}
	}
	return ""
}

// RepairOptions controls metadata repair for one or all apps.
type RepairOptions struct {
	Executable string // empty = all apps
	FromGithub bool
	From       string // owner/repo or catalog name
}

// Repair fixes source metadata so automatic updates can resolve the correct channel.
// Returns the list of repaired executable names.
func Repair(cfg config.Store, opts RepairOptions) ([]string, error) {
	apps, err := List(cfg)
	if err != nil {
		return nil, fmt.Errorf("list apps: %w", err)
	}

	var repaired []string
	for i := range apps {
		app := &apps[i]
		if opts.Executable != "" && !strings.EqualFold(app.Executable, opts.Executable) {
			continue
		}

		before, _ := json.Marshal(app.Source)
		changed := false

		// Explicit override from CLI
		if opts.From != "" {
			if opts.FromGithub {
				owner, repo, ok := parseGitHubRepoFromURL(opts.From)
				if !ok {
					// treat as owner/repo literal
					parts := strings.Split(strings.Trim(opts.From, "/"), "/")
					if len(parts) >= 2 {
						owner, repo = parts[len(parts)-2], parts[len(parts)-1]
						ok = true
					}
				}
				if !ok {
					return repaired, fmt.Errorf("invalid GitHub slug %q (expected owner/repo)", opts.From)
				}
				app.Source.Identifier = SourceGitHub
				app.Source.Meta.Slug = owner + "/" + repo
				changed = true
			} else {
				app.Source.Identifier = SourceAppmanIndex
				app.Source.Meta.Slug = opts.From
				changed = true
			}
		}

		normalizeSourceMetadata(app)

		// Ensure pattern from asset / filepath
		if app.Source.Meta.AssetName == "" && app.Filepath != "" {
			base := path.Base(app.Filepath)
			if strings.HasSuffix(strings.ToLower(base), ".appimage") {
				app.Source.Meta.AssetName = base
			}
		}
		if app.Source.Meta.AssetName != "" {
			app.Source.Meta.AssetPattern = helpers.DeriveAssetPattern(app.Source.Meta.AssetName)
		}

		after, _ := json.Marshal(app.Source)
		if string(before) != string(after) {
			changed = true
		}

		if !changed {
			if opts.Executable != "" {
				fmt.Printf("%s  %s metadata looks fine\n", tui.Green("✓"), tui.Yellow(app.Executable))
			}
			continue
		}

		if err := writeIndexFile(app, types.InstallOptions{Executable: app.Executable}, cfg); err != nil {
			return repaired, fmt.Errorf("write index for %s: %w", app.Executable, err)
		}

		src := app.Source.Identifier
		switch src {
		case SourceGitHub:
			src = "GitHub " + app.Source.Meta.Slug
		case SourceAppmanIndex:
			src = "catalog"
		case SourceDirectURL:
			src = "direct URL"
		}
		fmt.Printf("%s  Repaired %s → source: %s", tui.Green("✓"), tui.Yellow(app.Executable), src)
		if app.Source.Meta.AssetName != "" {
			fmt.Printf(", asset: %s", app.Source.Meta.AssetName)
		}
		if len(app.Source.Meta.AssetPattern) > 0 {
			fmt.Printf(", pattern: [%s]", strings.Join(app.Source.Meta.AssetPattern, ", "))
		}
		fmt.Println()
		repaired = append(repaired, app.Executable)
	}

	if opts.Executable != "" && len(repaired) == 0 {
		// Check if app exists
		found := false
		for _, a := range apps {
			if strings.EqualFold(a.Executable, opts.Executable) {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("%s is not installed", opts.Executable)
		}
	}

	return repaired, nil
}
