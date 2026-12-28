package appimage

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"appman/internal/helpers"
	"github.com/adrg/xdg"
)

const (
	menuDirPerm   = 0o755
	menuEntryPerm = 0o644
	appmanIDKey   = "X-Appman-Id"
)

// menuEntryPath returns the path of the application menu entry of an app.
func menuEntryPath(executable string) string {
	return filepath.Join(xdg.DataHome, "applications", executable+".desktop")
}

// installMenuEntry copies a desktop file to the application menu.
//
// It does not use "xdg-desktop-menu install": that command also makes the app
// a default for all its MIME types in the old defaults.list.
func installMenuEntry(desktopFile, executable string) error {
	data, err := os.ReadFile(filepath.Clean(desktopFile))
	if err != nil {
		return fmt.Errorf("read desktop file: %w", err)
	}

	target := menuEntryPath(executable)
	if err := os.MkdirAll(filepath.Dir(target), menuDirPerm); err != nil {
		return fmt.Errorf("create menu directory: %w", err)
	}
	if err := helpers.WriteFileAtomic(target, data, menuEntryPerm); err != nil {
		return fmt.Errorf("write menu entry: %w", err)
	}
	updateMenuCache()
	return nil
}

// ownsMenuEntry reports whether appman made the menu entry of the app. An entry
// with the same name can come from the user or from another program.
func ownsMenuEntry(executable string) bool {
	if helpers.ValidateAppName(executable) != nil {
		return false
	}
	data, err := os.ReadFile(menuEntryPath(executable))
	if err != nil {
		return false
	}
	binFile := filepath.Join(binDirPath(), executable)
	for line := range strings.Lines(string(data)) {
		key, value, _ := strings.Cut(line, "=")
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case appmanIDKey:
			return value == executable
		case "TryExec":
			// Entries from old versions have no ID.
			if value == binFile {
				return true
			}
		}
	}
	return false
}

// removeMenuEntry deletes the menu entry of the app if appman made it.
func removeMenuEntry(executable string) error {
	if !ownsMenuEntry(executable) {
		return nil
	}
	if err := removeFile(menuEntryPath(executable)); err != nil {
		return err
	}
	updateMenuCache()
	return nil
}

// updateMenuCache refreshes the list of apps that can open each MIME type. The
// menu works without it, so a failure is only logged.
func updateMenuCache() {
	if !commandExists("update-desktop-database") {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	dir := filepath.Join(xdg.DataHome, "applications")
	if out, err := exec.CommandContext(ctx, "update-desktop-database", dir).CombinedOutput(); err != nil { //nolint:gosec // G204: dir is the applications folder of the user
		logger.Warnf("Failed to run update-desktop-database: %s: %s", err, out)
	}
}

// removeFile deletes a file. An empty path or a missing file is not an error.
func removeFile(path string) error {
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
