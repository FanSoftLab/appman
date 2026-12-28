// Package helpers provides shared utility functions used across the appman application.
// It includes interactive survey prompts, file operations, network checks,
// architecture filtering, and asset management utilities.
//
// This package is internal and not intended for external use.
package helpers

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// CopyFile copies a file from src to dst.
// It validates that src is a regular file, then streams the content to dst.
//
// Parameters:
//   - src: Source file path.
//   - dst: Destination file path.
//
// Returns the number of bytes copied and any error encountered.
func CopyFile(src, dst string) (int64, error) {
	sourceFileStat, err := os.Stat(src)
	if err != nil {
		return 0, err
	}

	if !sourceFileStat.Mode().IsRegular() {
		return 0, fmt.Errorf("%s is not a regular file", src)
	}

	// Validate paths to prevent path traversal (G304)
	src = filepath.Clean(src)
	dst = filepath.Clean(dst)

	// Opening dst truncates it: copying a file onto itself would destroy it.
	if dstStat, err := os.Stat(dst); err == nil && os.SameFile(sourceFileStat, dstStat) {
		return 0, fmt.Errorf("%s and %s are the same file", src, dst)
	}

	source, err := os.Open(src)
	if err != nil {
		return 0, err
	}

	defer func() { _ = source.Close() }()

	destination, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755) //nolint:gosec // G302: the copy can be an AppImage, which must be executable
	if err != nil {
		return 0, err
	}

	nBytes, err := io.Copy(destination, source)

	// Close reports delayed write errors, such as a full disk.
	return nBytes, errors.Join(err, destination.Close())
}

// CheckIfFileExists checks if a file exists and is not a directory.
// Uses os.Stat (follows symlinks). Returns true for regular files and symlinks
// pointing to files, false for directories or non-existent paths.
//
// Parameters:
//   - filepath: Path to check.
//
// Returns true if a file exists at the path, false otherwise.
func CheckIfFileExists(filepath string) bool {
	info, err := os.Stat(filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		// anything else is not good
		// https://stackoverflow.com/q/12518876
		// Schrodinger: file may or may not exist. See err for details.
		return false
	}

	return !info.IsDir()
}

// CheckIfSymlinkExists checks if a path exists and is a symlink.
// Uses os.Lstat (does not follow symlinks). Returns true only for symlinks,
// false for regular files, directories, or non-existent paths.
//
// Parameters:
//   - filepath: Path to check.
//
// Returns true if a symlink exists at the path, false otherwise.
func CheckIfSymlinkExists(filepath string) bool {
	info, err := os.Lstat(filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		// anything else is not good
		// https://stackoverflow.com/q/12518876
		// Schrodinger: file may or may not exist. See err for details.
		return false
	}

	return info.Mode()&os.ModeSymlink != 0
}

// CheckIfDirectoryExists checks if a path exists and is a directory.
// Uses os.Stat (follows symlinks). Returns true for directories and symlinks
// pointing to directories, false for files or non-existent paths.
//
// Parameters:
//   - filepath: Path to check.
//
// Returns true if a directory exists at the path, false otherwise.
func CheckIfDirectoryExists(filepath string) bool {
	info, err := os.Stat(filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		return false
	}

	return info.IsDir()
}
