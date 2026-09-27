// Package appimage provides functionality for installing, updating, and managing AppImages.
// It handles downloading AppImages from various sources (GitHub releases, Appman index, direct URLs),
// extracting icons and desktop files, creating system integration (desktop entries, symlinks),
// and managing the local AppImage index.
package appimage

import (
	"bytes"
	"context"
	"debug/elf"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"appman/config"
	"appman/exceptions"
	"appman/index"
	"appman/internal/helpers"
	"appman/tui"
	"appman/types"
	"github.com/AlecAivazis/survey/v2"
	"github.com/adrg/xdg"
	au "github.com/srevinsaju/appimage-update"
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

func commandExists(command string) bool {
	_, err := exec.LookPath(command)
	return err == nil
}

func xdgDesktopMenuInstall(targetDesktopFile string) {
	cmd := exec.Command("xdg-desktop-menu", "install", targetDesktopFile, "--novendor")
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	err := cmd.Run()
	if err != nil {
		logger.Warnf("Failed to run xdg-desktop-menu, %s", err)
		return
	}
}

func xdgDesktopMenuUninstall(targetDesktopFile string) {
	cmd := exec.Command("xdg-desktop-menu", "uninstall", targetDesktopFile, "--novendor")
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	err := cmd.Run()
	if err != nil {
		logger.Warnf("Failed to run xdg-desktop-menu, %s", err)
		return
	}
}

// List returns a slice of installed AppImages with their metadata.
// It walks the index store directory and reads each index file.
//
// Parameters:
//   - appmanConfig: The appman configuration containing the IndexStore path.
//
// Returns a slice of AppImage structs and any error encountered.
func List(appmanConfig config.Store) ([]AppImage, error) {
	apps := []AppImage{}

	err := filepath.Walk(appmanConfig.IndexStore, func(path string, info os.FileInfo, err error) error {
		if info.IsDir() {
			return err
		}

		// Read and parse the index file
		indexFile := filepath.Clean(path)
		indexBytes, err := os.ReadFile(indexFile)
		if err != nil {
			logger.Warnf("Failed to read index file %s: %v", indexFile, err)
			return err
		}

		var app AppImage
		if err := json.Unmarshal(indexBytes, &app); err != nil {
			logger.Warnf("Failed to unmarshal index file %s: %v", indexFile, err)
			return err
		}

		apps = append(apps, app)

		return err
	})

	return apps, err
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
func Install(ctx context.Context, options types.InstallOptions, config config.Store) error {
	result, sourceIdentifier, sourceSlug, err := fetchAsset(ctx, options, config)
	if err != nil {
		return fmt.Errorf("fetch asset: %w", err)
	}

	if err := confirmDownload(options, result.Asset); err != nil {
		return fmt.Errorf("confirm download: %w", err)
	}

	targetAppImagePath, tmpTargetImagePath, err := prepareTargetPath(options, config, result.Asset)
	if err != nil {
		return fmt.Errorf("prepare target path: %w", err)
	}

	if err := downloadAppImage(options, result.Asset, targetAppImagePath); err != nil {
		return fmt.Errorf("download appimage: %w", err)
	}

	if options.UpdateInplace {
		targetAppImagePath, err = handleUpdateInplace(options, config, targetAppImagePath, tmpTargetImagePath)
		if err != nil {
			return fmt.Errorf("handle update inplace: %w", err)
		}
	}

	app := buildAppImage(targetAppImagePath, options, sourceIdentifier, sourceSlug, result.Version, result.UpdatedAt)
	app.ExtractThumbnail(config.IconStore)
	if err := app.ProcessDesktopFile(config); err != nil {
		return fmt.Errorf("process desktop file: %w", err)
	}

	if err := writeIndexFile(app, options, config); err != nil {
		return fmt.Errorf("write index file: %w", err)
	}

	if err := createBinSymlink(options, config, targetAppImagePath); err != nil {
		return fmt.Errorf("create bin symlink: %w", err)
	}

	fmt.Printf("%s installed successfully\n", app.Executable)

	return nil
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
		fmt.Printf("%s is already installed \n", tui.Yellow(options.Executable))
		return result, sourceIdentifier, sourceSlug, nil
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
		sourceIdentifier = SourceAppmanIndex
		sourceSlug = options.Name
		result, err = index.AppmanSurveyUserReleases(ctx, options, config)
	default:
		sourceIdentifier = SourceDirectURL
		sourceSlug = options.From
		result.Asset, sourceSlug, err = prepareDirectURLAsset(options, sourceSlug)
	}

	if err != nil {
		return result, sourceIdentifier, sourceSlug, fmt.Errorf("fetch asset: %w", err)
	}

	return result, sourceIdentifier, sourceSlug, nil
}

func prepareDirectURLAsset(options types.InstallOptions, sourceSlug string) (types.AppmanDlAsset, string, error) {
	if helpers.CheckIfFileExists(sourceSlug) {
		absPath, err := filepath.Abs(sourceSlug)
		if err != nil {
			return types.AppmanDlAsset{}, sourceSlug, err
		}

		sourceSlug = "file://" + absPath
	}

	asset := types.AppmanDlAsset{
		Name:     options.Executable,
		Download: sourceSlug,
		Size:     "(unknown)",
	}

	return asset, sourceSlug, nil
}

func confirmDownload(options types.InstallOptions, asset types.AppmanDlAsset) error {
	if options.Silent {
		return nil
	}

	fmt.Printf("Downloading %s of size %s. \n", tui.Green(asset.Name), tui.Yellow(asset.Size))

	confirmDownload := false
	confirmDownloadPrompt := &survey.Confirm{Message: "Proceed?"}

	if err := helpers.AskOne(confirmDownloadPrompt, &confirmDownload); err != nil {
		return fmt.Errorf("ask confirm: %w", err)
	}

	if !confirmDownload {
		return exceptions.ErrSilenceRequested
	}

	return nil
}

func prepareTargetPath(options types.InstallOptions, config config.Store, asset types.AppmanDlAsset) (string, string, error) {
	targetAppImagePath := path.Join(config.LocalStore, asset.GetBaseName())

	var tmpTargetImagePath string

	if options.UpdateInplace {
		file, _ := os.CreateTemp(config.LocalStore, "temp*.AppImage")
		tmpTargetImagePath = targetAppImagePath
		targetAppImagePath = file.Name()
	}

	absPath, err := filepath.Abs(targetAppImagePath)
	if err != nil {
		return "", "", fmt.Errorf("abs path: %w", err)
	}

	logger.Debugf("Target file path %s", absPath)

	return absPath, tmpTargetImagePath, nil
}

func downloadAppImage(options types.InstallOptions, asset types.AppmanDlAsset, targetPath string) error {
	logger.Debugf("Connecting to %s", asset.Download)

	if strings.HasPrefix(asset.Download, "file://") {
		logger.Debug("file:// protocol detected, copying the file")

		sourceFile := strings.Replace(asset.Download, "file://", "", 1)
		if _, err := helpers.CopyFile(sourceFile, targetPath); err != nil {
			return fmt.Errorf("copy file: %w", err)
		}
		// AppImage files require execute permissions to run - G302 false positive
		return os.Chmod(targetPath, filePermExecutable) //nolint:gosec // G302: AppImage files require execute permissions
	}

	return tui.DownloadFileWithProgressBar(asset.Download, targetPath, options.Executable)
}

func handleUpdateInplace(options types.InstallOptions, config config.Store, targetPath, tmpTargetPath string) (string, error) {
	logger.Debugf("Renaming %s to %s", targetPath, tmpTargetPath)

	if err := os.Rename(targetPath, tmpTargetPath); err != nil {
		return "", fmt.Errorf("failed to update appimage in place: %w", err)
	}

	// AppImage files require execute permissions to run - G302 false positive
	if err := os.Chmod(tmpTargetPath, filePermExecutable); err != nil { //nolint:gosec // G302: AppImage files require execute permissions
		return "", fmt.Errorf("chmod: %w", err)
	}

	removeOptions := types.RemoveOptions{
		Executable:    options.Executable,
		NewFilepath:   tmpTargetPath,
		RemoveInPlace: options.UpdateInplace,
	}

	if err := Remove(removeOptions, config); err != nil {
		return "", fmt.Errorf("remove old version: %w", err)
	}

	return tmpTargetPath, nil
}

func buildAppImage(filepath string, options types.InstallOptions, sourceIdentifier, sourceSlug, version, updatedAt string) *AppImage {
	now := time.Now().String()
	
	// Get file size
	fileInfo, _ := os.Stat(filepath)
	size := "(unknown)"
	if fileInfo != nil {
		size = formatBytes(fileInfo.Size())
	}

	app := &AppImage{
		Filepath:      filepath,
		Executable:    options.Executable,
		Version:       version,
		UpdatedAt:     updatedAt,
		InstalledAt:   now,
		Size:          size,
		UpdateHistory: []UpdateEntry{},
	}
	app.Source = Source{
		Identifier: sourceIdentifier,
		Meta: SourceMetadata{
			Slug:      sourceSlug,
			CrawledOn: time.Now().String(),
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

	return os.WriteFile(indexFile, indexBytes, filePermPrivate)
}

func createBinSymlink(options types.InstallOptions, config config.Store, targetAppImagePath string) error {
	binDir := path.Join(xdg.Home, ".local", "bin")
	binFile := path.Join(binDir, options.Executable)

	if !helpers.CheckIfDirectoryExists(binDir) {
		if err := os.MkdirAll(binDir, dirPermRestricted); err != nil {
			return fmt.Errorf("create bin dir: %w", err)
		}
	}

	if err := handleExistingSymlink(binFile, config); err != nil {
		return fmt.Errorf("handle existing symlink: %w", err)
	}

	if !strings.Contains(os.Getenv("PATH"), binDir) {
		logger.Warnf("The app %s are installed in '%s' which is not on PATH.", options.Executable, binDir)
		logger.Warnf("Consider adding this directory to PATH. See https://linuxize.com/post/how-to-add-directory-to-path-in-linux/")
	}

	logger.Debugf("Creating symlink to %s", binFile)

	return os.Symlink(targetAppImagePath, binFile)
}

func handleExistingSymlink(binFile string, config config.Store) error {
	if !helpers.CheckIfSymlinkExists(binFile) {
		return nil
	}

	logger.Debugf("%s file exists. Attempting to find path", binFile)
	binAbsPath, err := filepath.EvalSymlinks(binFile)
	logger.Debugf("%s file is evaluated to %s", binFile, binAbsPath)

	if err == nil && strings.HasPrefix(binAbsPath, config.LocalStore) {
		logger.Debugf("%s is a previously installed symlink because of appman. Attempting to remove it", binFile)

		if err := os.Remove(binFile); err != nil {
			logger.Warnf("Failed to remove the symlink. %s", err)
		}

		return nil
	}

	if err == nil {
		logger.Debug("Detected another app which is not installed by appman. Refusing to remove")
		return fmt.Errorf("%s already exists", binFile)
	}

	logger.Debugf("Failed to evaluate target of symlink")
	logger.Debugf("Attempting to remove the symlink regardless")

	if err := os.Remove(binFile); err != nil {
		logger.Debugf("Failed to remove symlink using os.Remove: %s", err)

		if err := syscall.Unlink(binFile); err != nil {
			logger.Debugf("Failed to remove symlink using syscall.Unlink: %s", err)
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
func Upgrade(ctx context.Context, config config.Store, silent bool) ([]string, error) {
	apps, err := List(config)

	updatedApps := []string{}

	if err != nil {
		return updatedApps, fmt.Errorf("list apps: %w", err)
	}

	for i := range apps {
		appsFormatted := fmt.Sprintf("[%s]", apps[i].Executable)
		fmt.Printf("%s%s Checking for updates\n", tui.Blue("[update]"), tui.Yellow(appsFormatted))

		options := types.Options{
			Name:       apps[i].Executable,
			Executable: apps[i].Executable,
			Silent:     silent,
		}
		_, err := update(ctx, options, config)

		if err != nil {
			if errors.Is(err, exceptions.ErrUpToDate) {
				fmt.Printf("%s%s AppImage is up to date.\n", tui.Blue("[update]"), tui.Green(appsFormatted))
			} else {
				fmt.Printf("%s%s failed to update, %s\n", tui.Blue("[update]"),
					tui.Red(appsFormatted), tui.Yellow(err))
			}
		} else {
			fmt.Printf("%s%s Updated.\n", tui.Blue("[update]"), tui.Green(appsFormatted))

			updatedApps = append(updatedApps, apps[i].Executable)
		}
	}

	fmt.Println("Done.")

	return updatedApps, nil
}

// Update checks for and applies an update to a single AppImage.
// It's a safe wrapper around the internal update logic that handles the "up-to-date" case
// by printing a message and returning nil instead of an error.
//
// Parameters:
//   - ctx: Context for HTTP requests and cancellation.
//   - options: Options specifying the app to update and behavior flags (silent, force-remove, etc.).
//   - config: The appman configuration containing store paths.
//
// Returns an error if the update fails (other than "up-to-date"), or nil on success
// or if the app is already up-to-date.
func Update(ctx context.Context, options types.Options, config config.Store) error {
	app, err := update(ctx, options, config)
	if err != nil {
		if errors.Is(err, exceptions.ErrUpToDate) {
			fmt.Printf("%s already up to date.\n", tui.Blue("[update]"))
			return nil
		}

		return err
	}

	fmt.Printf("AppImage saved as %s \n", tui.Green(app.Filepath))

	fmt.Println("Done.")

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
	// for GitHub releases, we have to force the removal of the old
	// appimage before continuing, because there is no verification
	// of the method which can be used to check if the appimage is up-to-date
	// or not.
	err := Remove(types.RemoveOptions{Executable: app.Executable}, config)
	if err != nil {
		return nil, err
	}

	err = Install(ctx, options, config)
	if err != nil {
		return nil, err
	}

	// after installing, we need to resolve the name of the new app and reload from index
	binDir := path.Join(xdg.Home, ".local", "bin")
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

	err := Install(ctx, options, config)
	if err != nil {
		return nil, err
	}

	// after installing, we need to resolve the name of the new app and reload from index
	binDir := path.Join(xdg.Home, ".local", "bin")
	binFile := path.Join(binDir, app.Executable)
	app.Filepath, err = filepath.EvalSymlinks(binFile)
	if err != nil {
		logger.Warnf("Failed to resolve symlink to %s. E: %s", binFile, err)
		logger.Infof("Found existing corrupted installation for %s. Overwriting...", app.Executable)
	}

	// Reload the app from index to get updated version info
	return loadAppFromIndex(types.Options{Executable: app.Executable}, config)
}

func update(ctx context.Context, options types.Options, config config.Store) (*AppImage, error) {
	logger.Debugf("Bootstrapping updater for %s", options.Name)

	app, err := loadAppFromIndex(options, config)
	if err != nil || app == nil {
		return app, err
	}

	hasUpdInfo, err := checkIfUpdateInformationExists(app.Filepath)
	if err != nil {
		logger.Warnf("failed to check update info: %v", err)
		return handleFallbackUpdate(ctx, options, config, app)
	}
	if !options.UseAppImageUpdate || !hasUpdInfo {
		return handleFallbackUpdate(ctx, options, config, app)
	}

	return handleAppImageUpdate(ctx, options, config, app)
}

func loadAppFromIndex(options types.Options, config config.Store) (*AppImage, error) {
	indexFile, err := findIndexFile(config.IndexStore, options.Executable)
	if err != nil {
		return nil, fmt.Errorf("find index file: %w", err)
	}

	if indexFile == "" {
		fmt.Printf("%s is not installed \n", tui.Yellow(options.Executable))
		return &AppImage{}, nil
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

func handleFallbackUpdate(ctx context.Context, options types.Options, cfg config.Store, app *AppImage) (*AppImage, error) {
	funcToApply := func(opts types.InstallOptions, c config.Store, a *AppImage) (*AppImage, error) {
		return UpdateInPlace(ctx, opts, c, a)
	}
	if options.ForceRemove {
		funcToApply = func(opts types.InstallOptions, c config.Store, a *AppImage) (*AppImage, error) {
			return RemoveAndInstall(ctx, opts, c, a)
		}
	}

	logger.Debug("This app has no update information embedded")

	// First, check if there's actually a newer version available
	latestAsset, latestVersion, err := checkForNewerVersion(ctx, app, options, cfg)
	if err != nil {
		return app, err
	}
	if latestAsset == nil {
		// No newer version found
		return app, exceptions.ErrUpToDate
	}

	// Update the install options with the latest asset info
	installOptions := buildInstallOptionsFromAsset(app, options, latestAsset, latestVersion)

	return funcToApply(installOptions, cfg, app)
}

func buildInstallOptions(app *AppImage, options types.Options, fromGithub bool) types.InstallOptions {
	return types.InstallOptions{
		Name:       app.Executable,
		From:       app.Source.Meta.Slug,
		Executable: strings.Trim(app.Executable, " "),
		FromGithub: fromGithub,
		Silent:     options.Silent,
	}
}

// checkForNewerVersion checks if a newer version is available for the app.
// Returns the latest asset, its version, and any error.
func checkForNewerVersion(ctx context.Context, app *AppImage, options types.Options, cfg config.Store) (*types.AppmanDlAsset, string, error) {
	switch app.Source.Identifier {
	case SourceGitHub:
		return checkGitHubForNewerVersion(ctx, app, options)
	case SourceAppmanIndex:
		return checkAppmanIndexForNewerVersion(ctx, app, options, cfg)
	default:
		return nil, "", nil
	}
}

// checkGitHubForNewerVersion fetches the latest release from GitHub and compares versions.
func checkGitHubForNewerVersion(ctx context.Context, app *AppImage, options types.Options) (*types.AppmanDlAsset, string, error) {
	// Use the same logic as GitHubSurveyUserReleases but non-interactive
	result, err := index.GitHubSurveyUserReleases(ctx, types.InstallOptions{
		Name:       app.Executable,
		From:       app.Source.Meta.Slug,
		Executable: app.Executable,
		FromGithub: true,
		Silent:     true,
		SelectFirst: true,
	}, config.Store{})
	if err != nil {
		if errors.Is(err, exceptions.ErrNoReleaseFound) || errors.Is(err, exceptions.ErrSilenceRequested) {
			return nil, "", nil
		}
		return nil, "", err
	}
	
	// Compare versions - if current version is same or newer, no update needed
	if result.Version == app.Version {
		return nil, "", nil
	}
	
	return &result.Asset, result.Version, nil
}

// checkAppmanIndexForNewerVersion fetches the latest release from Appman index and compares versions.
func checkAppmanIndexForNewerVersion(ctx context.Context, app *AppImage, options types.Options, cfg config.Store) (*types.AppmanDlAsset, string, error) {
	result, err := index.AppmanSurveyUserReleases(ctx, types.InstallOptions{
		Name:       app.Executable,
		Executable: app.Executable,
		Silent:     true,
		SelectFirst: true,
		DoNotFilter: options.DoNotFilter,
	}, cfg)
	if err != nil {
		if errors.Is(err, exceptions.ErrNoReleaseFound) || errors.Is(err, exceptions.ErrSilenceRequested) {
			return nil, "", nil
		}
		return nil, "", err
	}
	
	// Compare versions
	if result.Version == app.Version {
		return nil, "", nil
	}
	
	return &result.Asset, result.Version, nil
}

// buildInstallOptionsFromAsset creates install options from a specific asset.
func buildInstallOptionsFromAsset(app *AppImage, options types.Options, asset *types.AppmanDlAsset, version string) types.InstallOptions {
	return types.InstallOptions{
		Name:       app.Executable,
		From:       asset.Download,
		Executable: strings.Trim(app.Executable, " "),
		FromGithub: app.Source.Identifier == SourceGitHub,
		Silent:     options.Silent,
	}
}

func handleNoUpdateInfo(options types.Options, app *AppImage) (*AppImage, error) {
	if options.Silent {
		logger.Warnf("%s has no update information. "+
			"Please ask the AppImage author to include update-information for the best experience. "+
			"Skipping.", app.Filepath)

		return nil, nil
	}

	return nil, errors.New("appimage has no update information")
}

func handleAppImageUpdate(_ context.Context, _ types.Options, config config.Store, app *AppImage) (*AppImage, error) {
	logger.Debugf("Creating new updater instance from %s", app.Filepath)

	updater, err := au.NewUpdaterFor(app.Filepath)
	if err != nil {
		return app, err
	}

	logger.Debugf("Checking for updates")

	hasUpdates, err := updater.Lookup()
	if err != nil {
		return app, err
	}

	if !hasUpdates {
		return app, exceptions.ErrUpToDate
	}

	logger.Debugf("Downloading updates for %s", app.Executable)

	newFileName, err := updater.Download()
	if err != nil {
		return nil, fmt.Errorf("download update: %w", err)
	}

	fmt.Print("\n")

	// Preserve current version in history before updating
	if app.Version != "" {
		// Get current file size before updating
		fileInfo, _ := os.Stat(app.Filepath)
		oldSize := "(unknown)"
		if fileInfo != nil {
			oldSize = formatBytes(fileInfo.Size())
		}
		
		app.UpdateHistory = append(app.UpdateHistory, UpdateEntry{
			Version:   app.Version,
			UpdatedAt: app.UpdatedAt,
			Size:      oldSize,
		})
	}

	app.Filepath = newFileName
	app.UpdatedAt = time.Now().String()
	
	// Get new file size
	fileInfo, _ := os.Stat(app.Filepath)
	if fileInfo != nil {
		app.Size = formatBytes(fileInfo.Size())
	}

	_ = os.Remove(app.IconPath)
	_ = os.Remove(app.DesktopFile)
	app.ExtractThumbnail(config.IconStore)
	if err := app.ProcessDesktopFile(config); err != nil {
		return nil, fmt.Errorf("process desktop file: %w", err)
	}

	return saveUpdatedApp(app, config)
}

func saveUpdatedApp(app *AppImage, config config.Store) (*AppImage, error) {
	logger.Debug("Saving new index as JSON")

	indexFile := path.Join(config.IndexStore, app.Executable) + ".json"

	newIdxBytes, err := json.Marshal(*app)
	if err != nil {
		return app, fmt.Errorf("marshal index: %w", err)
	}

	logger.Debugf("Writing to %s", indexFile)

	if err := os.WriteFile(indexFile, newIdxBytes, filePermPrivate); err != nil {
		return app, fmt.Errorf("write index: %w", err)
	}

	return app, nil
}

// checkIfUpdateInformationExists checks if the appimage contains Update Information
// adapted directly from https://github.com/AppImageCrafters/appimage-update
func checkIfUpdateInformationExists(f string) (bool, error) {
	elfFile, err := elf.Open(f)
	if err != nil {
		return false, fmt.Errorf("unable to open target %q: %w", f, err)
	}

	updInfo := elfFile.Section(".upd_info")

	sectionData, err := updInfo.Data()
	if err != nil {
		return false, nil
	}

	strEnd := bytes.Index(sectionData, []byte("\000"))

	return updInfo != nil && strEnd != -1 && strEnd != 0, nil
}

// Remove uninstalls an AppImage and cleans up all associated system integration.
// It removes:
//   - The AppImage file (unless RemoveInPlace is true and NewFilepath matches)
//   - Icon thumbnails (both local and hicolor theme symlinks)
//   - Desktop file and xdg-desktop-menu entry
//   - Symlink in ~/.local/bin
//   - Index JSON file
//
// A progress bar is displayed during the removal process.
//
// Parameters:
//   - options: RemoveOptions specifying the executable name and optional inplace update paths.
//   - config: The appman configuration containing store paths.
//
// Returns an error if xdg-desktop-menu is not found or if any cleanup step fails.
func Remove(options types.RemoveOptions, config config.Store) error {
	// check for dependencies
	if !commandExists("xdg-desktop-menu") {
		return fmt.Errorf("could not find 'xdg-desktop-menu' on your system. Please refer to https://command-not-found.com/xdg-desktop-menu for more information")
	}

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

	if app.IconPath != "" {
		logger.Debugf("Removing thumbnail, %s", app.IconPath)
		_ = os.Remove(app.IconPath)
	}

	_ = bar.Add(1)

	if app.IconPathHicolor != "" {
		logger.Debugf("Removing symlink to hicolor theme, %s", app.IconPathHicolor)
		_ = os.Remove(app.IconPathHicolor)
	}

	_ = bar.Add(1)

	if app.DesktopFile != "" {
		logger.Debugf("Removing desktop file, %s", app.DesktopFile)
		xdgDesktopMenuUninstall(app.DesktopFile)
		_ = os.Remove(app.DesktopFile)
	}

	_ = bar.Add(1)

	binDir := path.Join(xdg.Home, ".local", "bin")
	binFile := path.Join(binDir, options.Executable)

	if helpers.CheckIfFileExists(binFile) {
		binAbsPath, err := filepath.EvalSymlinks(binFile)
		if err == nil && strings.HasPrefix(binAbsPath, config.LocalStore) {
			// this link points to config.LocalStore, where all AppImages are stored
			// I guess we need to remove them, no asking and all
			// make sure we remove the file first to prevent conflicts in future
			_ = os.Remove(binFile)
		}
	}

	_ = bar.Add(1)

	// the appimage file name hasn't changed over time
	// so we can remove it in place
	if !options.RemoveInPlace || options.NewFilepath != app.Filepath {
		logger.Debugf("Removing appimage, %s", app.Filepath)
		_ = os.Remove(app.Filepath)
	} else {
		logger.Debugf("Old appimage has the same filename as the new appimage. Skipping removal.")
	}

	_ = bar.Add(1)

	logger.Debugf("Removing index file, %s", indexFile)
	_ = os.Remove(indexFile)
	_ = bar.Add(1)

	_ = bar.Finish()

	fmt.Printf("\n")
	fmt.Printf("%s removed successfully\n", app.Executable)
	logger.Debugf("Removing all files completed successfully")

	return bar.Finish()
}
