// Package helpers provides tests for the file utilities.
package helpers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyFile(t *testing.T) {
	tempDir := t.TempDir()

	// Create source file
	src := filepath.Join(tempDir, "source.txt")
	content := []byte("test content")
	if err := os.WriteFile(src, content, 0o644); err != nil {
		t.Fatalf("Failed to create source file: %v", err)
	}

	// Copy to destination
	dst := filepath.Join(tempDir, "dest.txt")
	n, err := CopyFile(src, dst)
	if err != nil {
		t.Fatalf("CopyFile failed: %v", err)
	}

	if n != int64(len(content)) {
		t.Errorf("CopyFile returned %d bytes, want %d", n, len(content))
	}

	// Verify destination content
	dstContent, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("Failed to read destination: %v", err)
	}
	if string(dstContent) != string(content) {
		t.Errorf("Destination content mismatch: got %q, want %q", string(dstContent), string(content))
	}

	// Verify permissions - AppImage files need execute perms
	info, err := os.Stat(dst)
	if err != nil {
		t.Fatalf("Failed to stat destination: %v", err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Errorf("Destination permissions = %o, want 0700", info.Mode().Perm())
	}
}

func TestCopyFileNonExistentSource(t *testing.T) {
	tempDir := t.TempDir()
	src := filepath.Join(tempDir, "nonexistent.txt")
	dst := filepath.Join(tempDir, "dest.txt")

	_, err := CopyFile(src, dst)
	if err == nil {
		t.Error("CopyFile should error for non-existent source")
	}
}

func TestCopyFileNotRegular(t *testing.T) {
	tempDir := t.TempDir()

	// Create a directory as source
	src := filepath.Join(tempDir, "somedir")
	if err := os.Mkdir(src, 0o755); err != nil {
		t.Fatalf("Failed to create source dir: %v", err)
	}

	dst := filepath.Join(tempDir, "dest.txt")
	_, err := CopyFile(src, dst)
	if err == nil {
		t.Error("CopyFile should error for non-regular file (directory)")
	}
}

func TestCheckIfFileExists(t *testing.T) {
	tempDir := t.TempDir()

	// Regular file
	file := filepath.Join(tempDir, "file.txt")
	if err := os.WriteFile(file, []byte("content"), 0o644); err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}
	if !CheckIfFileExists(file) {
		t.Error("CheckIfFileExists should return true for regular file")
	}

	// Directory
	dir := filepath.Join(tempDir, "dir")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("Failed to create dir: %v", err)
	}
	if CheckIfFileExists(dir) {
		t.Error("CheckIfFileExists should return false for directory")
	}

	// Non-existent
	nonexistent := filepath.Join(tempDir, "nonexistent")
	if CheckIfFileExists(nonexistent) {
		t.Error("CheckIfFileExists should return false for non-existent path")
	}

	// Symlink to file
	link := filepath.Join(tempDir, "link.txt")
	if err := os.Symlink(file, link); err != nil {
		t.Fatalf("Failed to create symlink: %v", err)
	}
	if !CheckIfFileExists(link) {
		t.Error("CheckIfFileExists should return true for symlink to file")
	}
}

func TestCheckIfSymlinkExists(t *testing.T) {
	tempDir := t.TempDir()

	// Regular file
	file := filepath.Join(tempDir, "file.txt")
	if err := os.WriteFile(file, []byte("content"), 0o644); err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}
	if CheckIfSymlinkExists(file) {
		t.Error("CheckIfSymlinkExists should return false for regular file")
	}

	// Directory
	dir := filepath.Join(tempDir, "dir")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("Failed to create dir: %v", err)
	}
	if CheckIfSymlinkExists(dir) {
		t.Error("CheckIfSymlinkExists should return false for directory")
	}

	// Non-existent
	nonexistent := filepath.Join(tempDir, "nonexistent")
	if CheckIfSymlinkExists(nonexistent) {
		t.Error("CheckIfSymlinkExists should return false for non-existent path")
	}

	// Symlink to file
	link := filepath.Join(tempDir, "link.txt")
	if err := os.Symlink(file, link); err != nil {
		t.Fatalf("Failed to create symlink: %v", err)
	}
	if !CheckIfSymlinkExists(link) {
		t.Error("CheckIfSymlinkExists should return true for symlink to file")
	}

	// Symlink to directory
	linkDir := filepath.Join(tempDir, "linkdir")
	if err := os.Symlink(dir, linkDir); err != nil {
		t.Fatalf("Failed to create symlink to dir: %v", err)
	}
	if CheckIfSymlinkExists(linkDir) {
		t.Error("CheckIfSymlinkExists should return false for symlink to directory (IsDir check)")
	}
}

func TestCheckIfDirectoryExists(t *testing.T) {
	tempDir := t.TempDir()

	// Directory
	dir := filepath.Join(tempDir, "dir")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("Failed to create dir: %v", err)
	}
	if !CheckIfDirectoryExists(dir) {
		t.Error("CheckIfDirectoryExists should return true for directory")
	}

	// Regular file
	file := filepath.Join(tempDir, "file.txt")
	if err := os.WriteFile(file, []byte("content"), 0o644); err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}
	if CheckIfDirectoryExists(file) {
		t.Error("CheckIfDirectoryExists should return false for regular file")
	}

	// Non-existent
	nonexistent := filepath.Join(tempDir, "nonexistent")
	if CheckIfDirectoryExists(nonexistent) {
		t.Error("CheckIfDirectoryExists should return false for non-existent path")
	}

	// Symlink to directory
	linkDir := filepath.Join(tempDir, "linkdir")
	if err := os.Symlink(dir, linkDir); err != nil {
		t.Fatalf("Failed to create symlink to dir: %v", err)
	}
	if !CheckIfDirectoryExists(linkDir) {
		t.Error("CheckIfDirectoryExists should return true for symlink to directory")
	}

	// Symlink to file
	fileLink := filepath.Join(tempDir, "filelink.txt")
	if err := os.Symlink(file, fileLink); err != nil {
		t.Fatalf("Failed to create symlink to file: %v", err)
	}
	if CheckIfDirectoryExists(fileLink) {
		t.Error("CheckIfDirectoryExists should return false for symlink to file")
	}
}
