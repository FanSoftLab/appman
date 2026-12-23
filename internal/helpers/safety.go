package helpers

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// ValidateAppName rejects names that cannot be used as a plain file name.
//
// The name becomes part of paths in ~/.local/bin, the index and icon stores.
// It can come from a remote catalog or an import file, so "../../.bashrc"
// must never reach a path join.
func ValidateAppName(name string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return errors.New("app name is empty")
	case len(name) > 200:
		return errors.New("app name is too long")
	case strings.HasPrefix(name, "."), strings.HasPrefix(name, "-"):
		return fmt.Errorf("invalid app name %q: it must not start with %q", name, name[:1])
	case strings.ContainsAny(name, `/\`):
		return fmt.Errorf("invalid app name %q: it must not contain slashes", name)
	case strings.ContainsFunc(name, unicode.IsControl):
		return fmt.Errorf("invalid app name %q: it contains control characters", name)
	}
	return nil
}

// WriteFileAtomic replaces path with data, or leaves the old file untouched
// when anything fails.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op after the rename
	if err := writeAndClose(tmp, data, perm); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func writeAndClose(f *os.File, data []byte, perm os.FileMode) error {
	_, err := f.Write(data)
	if err == nil {
		err = f.Chmod(perm)
	}
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}

// IsWithin reports whether path is located below dir. Both are compared
// literally and with the symlinks in dir resolved.
func IsWithin(dir, path string) bool {
	if dir == "" || path == "" {
		return false
	}
	dirs := []string{filepath.Clean(dir)}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil && resolved != dirs[0] {
		dirs = append(dirs, resolved)
	}
	for _, d := range dirs {
		rel, err := filepath.Rel(d, filepath.Clean(path))
		if err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}
