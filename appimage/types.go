// Package appimage provides functionality for installing, updating, and managing AppImages.
// It handles downloading AppImages from various sources (GitHub releases, Appman index, direct URLs),
// extracting icons and desktop files, creating system integration (desktop entries, symlinks),
// and managing the local AppImage index.
package appimage

import (
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/png" // register PNG decoder for icon extraction
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gabriel-vasile/mimetype"

	"appman/config"
	"appman/internal/helpers"
	"github.com/AlecAivazis/survey/v2"
	"github.com/adrg/xdg"
	"gopkg.in/ini.v1"
)

const (
	// SourceGitHub represents an AppImage sourced from a GitHub release.
	SourceGitHub = "git.github"
	// SourceDirectURL represents an AppImage sourced from a direct URL.
	SourceDirectURL = "raw.url"
	// SourceAppmanIndex represents an AppImage sourced from the Appman index.
	SourceAppmanIndex = "idx.appman"
)

// SourceMetadata holds metadata about the source of an AppImage.
// This profile is the single source of truth for automatic updates.
type SourceMetadata struct {
	Slug      string `json:"slug,omitempty"`
	URL       string `json:"url,omitempty"`
	CrawledOn string `json:"crawled_on,omitempty"`
	// AssetName is the last selected release asset filename.
	// Used during automatic updates to pick the matching architecture/variant.
	AssetName string `json:"asset_name,omitempty"`
	// AssetPattern is a list of stable tokens (arch, os, libc) derived from AssetName
	// so the same build family is selected after a version bump renames the file.
	AssetPattern []string `json:"asset_pattern,omitempty"`
}

// Source represents the source of an AppImage (GitHub, direct URL, or Appman index).
type Source struct {
	Identifier string         `json:"identifier,omitempty"`
	Meta       SourceMetadata `json:"meta,omitempty"`
}

// History action constants.
const (
	HistoryActionInstall = "install"
	HistoryActionUpdate  = "update"
)

// UpdateEntry represents a single version event in the app's history.
type UpdateEntry struct {
	Version   string `json:"version"`
	UpdatedAt string `json:"updated_at"`
	Size      string `json:"size,omitempty"`
	// Action is "install" or "update". Empty is treated as "update" for older indexes.
	Action string `json:"action,omitempty"`
}

// AppImage represents an installed AppImage with its metadata and system integration paths.
type AppImage struct {
	Filepath        string        `json:"filepath"`
	Executable      string        `json:"executable"`
	Version         string        `json:"version,omitempty"`
	UpdatedAt       string        `json:"updated_at,omitempty"`
	InstalledAt     string        `json:"installed_at,omitempty"`
	Size            string        `json:"size,omitempty"`
	UpdateHistory   []UpdateEntry `json:"update_history,omitempty"`
	IconPath        string        `json:"icon_path,omitempty"`
	IconPathHicolor string        `json:"icon_path_hicolor,omitempty"`
	DesktopFile     string        `json:"desktop_file,omitempty"`
	// Integrated is true when the user accepted (or config forced) desktop integration.
	// Used on update to re-apply the same choice without prompting again.
	Integrated bool   `json:"integrated,omitempty"`
	Source     Source `json:"source"`

	// Runtime-only flags (not persisted). Set by Install/Update before ProcessDesktopFile.
	skipIntegratePrompt bool `json:"-"`
	forceIntegrate      bool `json:"-"`
}

// ExtractThumbnail extracts the thumbnail from the AppImage's .DirIcon file
// and copies it to the target directory with the executable name.
func (appimage *AppImage) ExtractThumbnail(target string) {
	dir, err := os.MkdirTemp("", "appman")
	if err != nil {
		logger.Debug("Creating temporary directory for thumbnail extraction failed")
		return
	}

	defer func() { _ = os.RemoveAll(dir) }()

	dirIcon := appimage.Extract(dir, ".DirIcon")
	if _, err = os.Stat(dirIcon); os.IsNotExist(err) {
		logger.Debug("Attempt to extract .DirIcon was successful, but no target extracted file")
		return
	}

	buf, err := os.Open(filepath.Clean(dirIcon))
	if err != nil {
		logger.Warnf("Failed to open DirIcon: %s", err)
		return
	}

	defer func() { _ = buf.Close() }()

	ext := appimage.detectIconExtension(buf)
	if ext == "" {
		return
	}
	// mimetype.Extension() returns a leading dot (".png"); normalize to "png"
	ext = strings.TrimPrefix(ext, ".")
	if ext == "" {
		ext = "png"
	}

	im, err := appimage.decodePNGDimensions(buf, ext, dirIcon)
	if err != nil {
		return
	}

	baseIconName := fmt.Sprintf("%s.%s", appimage.Executable, ext)
	targetIconPath := path.Join(target, baseIconName)

	_, err = helpers.CopyFile(dirIcon, targetIconPath)
	if err != nil {
		logger.Warnf("copying thumbnail failed %s", err)
		return
	}

	xdgIconPath, err := appimage.getXDGIconPath(ext, im)
	if err != nil {
		logger.Warn(err)
		return
	}

	targetXdgIconPath := filepath.Join(xdgIconPath, baseIconName)
	if err = appimage.createIconSymlink(targetIconPath, targetXdgIconPath); err != nil {
		return
	}

	appimage.IconPath = targetIconPath
	appimage.IconPathHicolor = targetXdgIconPath

	logger.Debugf("Copied .DirIcon -> %s", targetIconPath)
}

func (appimage *AppImage) detectIconExtension(buf *os.File) string {
	logger.Debug("Trying to detect file type of the icon: supports .svg, .png")

	ext := "png"

	mtype, err := mimetype.DetectReader(buf)
	if err != nil {
		_, _ = buf.Seek(0, 0)

		if os.Getenv("APPMAN_IGNORE_MIMETYPE_CONFLICTS") != "1" {
			logger.Warn("Failed to detect file type from the .DirIcon image. Please create an issue on appman repository. Set APPMAN_IGNORE_MIMETYPE_CONFLICTS=1 as environment variable to ignore this error.")
			return ""
		}

		logger.Warn("Failed retrieving mimetype from the .Diricon image, ignoring this error because APPMAN_IGNORE_MIMETYPE_CONFLICTS is set as 1, on environment variables")
	} else {
		// Extension() includes a leading dot (e.g. ".png") — strip it for path building
		ext = strings.TrimPrefix(mtype.Extension(), ".")
		if ext == "" {
			ext = "png"
		}
	}

	if _, err := buf.Seek(0, 0); err != nil {
		logger.Warnf("Failed to seek icon file: %s", err)
		return ""
	}

	return ext
}

func (appimage *AppImage) decodePNGDimensions(buf *os.File, ext, dirIcon string) (image.Config, error) {
	var im image.Config
	if ext != "png" {
		return im, nil
	}

	logger.Debugf("Trying to read image dimensions from %s", dirIcon)
	logger.Debug("Decoding PNG image")

	im, _, err := image.DecodeConfig(buf)
	if err != nil {
		logger.Warn(err)
		return im, err
	}

	return im, nil
}

func (appimage *AppImage) getXDGIconPath(ext string, im image.Config) (string, error) {
	logger.Debugf("Calculating symlink location")

	if ext == "png" {
		return xdg.DataFile(fmt.Sprintf("icons/hicolor/%dx%d/apps/", im.Width, im.Width))
	}

	return xdg.DataFile("icons/hicolor/scalable/apps/")
}

func (appimage *AppImage) createIconSymlink(targetIconPath, targetXdgIconPath string) error {
	logger.Debugf("Attempting to create directory to %s", targetXdgIconPath)

	if err := os.MkdirAll(filepath.Dir(targetXdgIconPath), dirPermRestricted); err != nil {
		logger.Warn("Couldn't create target directory", filepath.Dir(targetXdgIconPath), err)
		logger.Warn("Not copying the icon.")

		return fmt.Errorf("mkdir: %w", err)
	}

	logger.Debugf("Attempting to create symlink to %s", targetXdgIconPath)

	if helpers.CheckIfSymlinkExists(targetXdgIconPath) {
		logger.Debugf("%s is an existing symlink. Attempting to remove it", targetXdgIconPath)

		if err := os.Remove(targetXdgIconPath); err != nil {
			logger.Debug("Failed to remove the existing thumbnail, ignoring.", err)
		}
	}

	if err := os.Symlink(targetIconPath, targetXdgIconPath); err != nil {
		logger.Warn(err)
		return fmt.Errorf("symlink: %w", err)
	}

	return nil
}

// Extract extracts a file from the AppImage using the appimage-extract command.
// Returns the path to the extracted file, or empty string on failure.
func (appimage AppImage) Extract(dir, relPath string) string {
	return appimage.extract(dir, relPath, 0)
}

const (
	// extractTimeout stops an AppImage that ignores --appimage-extract and
	// starts its normal program instead.
	extractTimeout  = 2 * time.Minute
	maxExtractLinks = 8
)

func (appimage AppImage) extract(dir, relPath string, depth int) string {
	logger.Debugf("Trying to extract %s", relPath)

	if depth > maxExtractLinks {
		logger.Warnf("Too many symlinks while extracting %s", relPath)
		return ""
	}
	if appimage.Filepath == "" {
		logger.Debug("AppImage filepath is empty")
		return ""
	}
	absPath, err := filepath.Abs(appimage.Filepath)
	if err != nil {
		logger.Debugf("Invalid AppImage filepath: %s", err)
		return ""
	}

	// A symlink inside the image can name any path: "../../etc/passwd" must
	// stay below squashfs-root.
	relPath = strings.TrimPrefix(path.Clean("/"+relPath), "/")

	ctx, cancel := context.WithTimeout(context.Background(), extractTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, absPath, "--appimage-extract", relPath) //nolint:gosec // G204: running the installed AppImage is the purpose
	cmd.Dir = dir
	cmd.WaitDelay = 2 * time.Second

	output, err := cmd.CombinedOutput()
	logger.Debug(string(output))
	if err != nil {
		logger.Debugf("%s --appimage-extract %s failed with %s.", appimage.Filepath, relPath, err)
		return ""
	}

	root := filepath.Join(dir, "squashfs-root")
	paths, err := filepath.Glob(filepath.Join(root, relPath))
	if err != nil {
		logger.Debugf("filepath.Glob failed: %v", err)
		return ""
	}
	if len(paths) == 0 {
		logger.Warnf("could not find any file matching pattern %s", relPath)
		return ""
	}

	found := paths[0]
	fileInfo, err := os.Lstat(found)
	if err != nil {
		logger.Debugf("Extracted file is not available: %s", err)
		return ""
	}

	if fileInfo.Mode()&os.ModeSymlink != 0 {
		link, err := os.Readlink(found)
		if err != nil {
			return ""
		}
		parts := strings.Split(link, "squashfs-root/")
		logger.Debugf("%s is a symlink to %s, resolving it.", found, link)
		return appimage.extract(dir, parts[len(parts)-1], depth+1)
	}

	// A parent directory can be a symlink out of the image as well.
	resolved, err := filepath.EvalSymlinks(found)
	if err != nil || !helpers.IsWithin(root, resolved) || !fileInfo.Mode().IsRegular() {
		logger.Warnf("Ignored %s: not a regular file inside the AppImage", relPath)
		return ""
	}

	return found
}

// ExtractDesktopFile extracts the .desktop file from the AppImage.
// Returns the desktop file contents as bytes, or error on failure.
func (appimage AppImage) ExtractDesktopFile() ([]byte, error) {
	dir, err := os.MkdirTemp("", "appman")
	if err != nil {
		logger.Debug("Creating temporary directory for thumbnail extraction failed")
		return []byte{}, fmt.Errorf("mkdir temp: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	logger.Debug("Trying to extract Desktop files")

	desktopFile := appimage.Extract(dir, "*.desktop")

	if desktopFile == "" {
		logger.Warn("No desktop file extracted")
		return []byte{}, errors.New("no desktop file found")
	}

	// Validate the desktop file path to prevent path traversal (G304)
	desktopFile = filepath.Clean(desktopFile)

	data, err := os.ReadFile(desktopFile)
	if err != nil {
		logger.Warnf("Reading desktop file failed %s", err)
		return []byte{}, fmt.Errorf("read desktop file: %w", err)
	}

	return data, nil
}

// desktopExec quotes a program path for the Exec key when it needs quotes.
func desktopExec(p string) string {
	p = strings.ReplaceAll(p, "%", "%%")
	if !strings.ContainsAny(p, " \t\"'\\><~|&;$*?#()`") {
		return p
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`).Replace(p) + `"`
}

// actionExec replaces the program in the Exec line of a desktop action and
// keeps its arguments: "app --new-window" becomes "/path/to/app --new-window".
func actionExec(binFile, line string) string {
	rest := strings.TrimSpace(line)
	next := func() (word string) {
		if quoted, ok := strings.CutPrefix(rest, `"`); ok {
			word, rest, _ = strings.Cut(quoted, `"`)
		} else {
			word, rest, _ = strings.Cut(rest, " ")
		}
		rest = strings.TrimSpace(rest)
		return word
	}

	prefix := ""
	word := next()
	if path.Base(word) == "env" {
		// "env NAME=value app": keep the variables.
		prefix = "env "
		for word = next(); strings.Contains(word, "="); word = next() {
			prefix += desktopExec(word) + " "
		}
	}
	return strings.TrimSpace(prefix + desktopExec(binFile) + " " + rest)
}

// ProcessDesktopFile extracts the desktop file, adds appimage
// specific keys, and updates them.
func (appimage *AppImage) ProcessDesktopFile(cfg config.Store) error {
	// These cases do not need a .desktop file in the AppImage.
	if cfg.Integrate == config.IntegrateNever || (appimage.skipIntegratePrompt && !appimage.forceIntegrate) {
		appimage.Integrated = false
		appimage.DesktopFile = ""
		return nil
	}

	ini.PrettyFormat = false

	data, err := appimage.ExtractDesktopFile()
	if err != nil {
		return fmt.Errorf("extract desktop file: %w", err)
	}

	logger.Debug("Parsing INI v1 desktop file")

	desktopFile, err := ini.LoadSources(ini.LoadOptions{IgnoreInlineComment: true}, data)
	if err != nil {
		logger.Debug("failed to parse desktop file with ini")
		return fmt.Errorf("parse desktop file: %w", err)
	}

	logger.Debug("Parse INI v1 desktop file completed with no errors ")

	desktopEntry := desktopFile.Section("Desktop Entry")

	// "false" means that the AppImage asks not to be integrated.
	if !appimage.forceIntegrate && strings.EqualFold(desktopEntry.Key("X-AppImage-Integrate").String(), "false") {
		appimage.Integrated = false
		appimage.DesktopFile = ""
		return nil
	}

	// Explicit override from Install/Update (bulk update / silent mode)
	if appimage.forceIntegrate {
		// proceed to integrate
	} else if cfg.Integrate == config.IntegrateAsk {
		// Only auto-continue when still integrated AND the .desktop file is present.
		// If the user deleted the .desktop, treat that as opt-out — never recreate it.
		stillIntegrated := appimage.Integrated &&
			appimage.DesktopFile != "" &&
			helpers.CheckIfFileExists(appimage.DesktopFile)
		if stillIntegrated {
			// proceed
		} else {
			// User removed desktop or never integrated — ask (or skip on silent via flags above)
			appimage.Integrated = false
			appimage.DesktopFile = ""
			integrateEnabled := false
			integrateEnabledPrompt := &survey.Confirm{
				Message: "Do you want to integrate this appimage?",
				Help:    "This will create shortcuts, icons and desktop files for this appimage",
			}

			err = helpers.AskOne(integrateEnabledPrompt, &integrateEnabled)
			if err != nil {
				logger.Warnf("Failed to ask prompt, %s", err)
				return fmt.Errorf("ask prompt: %w", err)
			}

			if !integrateEnabled {
				appimage.Integrated = false
				appimage.DesktopFile = ""
				return nil
			}
		}
	}

	appimage.Integrated = true
	appimage.ExtractThumbnail(cfg.IconStore)

	appImageIcon := desktopEntry.Key("Icon").String()
	desktopEntry.Key(appmanIDKey).SetValue(appimage.Executable)

	if cfg.CustomIconTheme || appimage.IconPath == "" {
		desktopEntry.Key("Icon").SetValue(appImageIcon)
	} else {
		desktopEntry.Key("Icon").SetValue(appimage.IconPath)
	}

	// set the name again, so that the name looks like
	// Name = appimagetool (AppImage)
	// as an identifier
	name := desktopEntry.Key("Name").String()
	suffix := cfg.AppImageSuffix
	desktopEntry.Key("Name").SetValue(name + suffix)

	// add Exec
	binFile := path.Join(binDirPath(), appimage.Executable)
	desktopEntry.Key("Exec").SetValue(desktopExec(binFile) + " %U")
	desktopEntry.Key("TryExec").SetValue(binFile)
	// With D-Bus activation the desktop ignores Exec and looks for a service
	// file that appman does not install.
	desktopEntry.DeleteKey("DBusActivatable")
	for _, section := range desktopFile.Sections() {
		if strings.HasPrefix(section.Name(), "Desktop Action ") && section.HasKey("Exec") {
			section.Key("Exec").SetValue(actionExec(binFile, section.Key("Exec").String()))
		}
	}

	tempDesktopDir := path.Join(cfg.LocalStore, "desktop")

	err = os.MkdirAll(tempDesktopDir, dirPermRestricted)
	if err != nil {
		return fmt.Errorf("failed to create desktop directory: %w", err)
	}

	targetDesktopFile := path.Join(tempDesktopDir, appimage.Executable+".desktop")
	logger.Debugf("Preparing %s for writing new desktop file", targetDesktopFile)

	err = desktopFile.SaveTo(targetDesktopFile)
	if err != nil {
		return fmt.Errorf("desktop file could not be saved to %s: %w", targetDesktopFile, err)
	}

	appimage.DesktopFile = targetDesktopFile

	if err := installMenuEntry(targetDesktopFile, appimage.Executable); err != nil {
		return err
	}

	// and they completed, happily ever after
	logger.Debugf("Desktop file successfully written to %s and added to the application menu", targetDesktopFile)
	return nil
}
