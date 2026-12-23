package helpers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateAppName(t *testing.T) {
	for _, name := range []string{"firefox", "visual studio code", "app-1.2_x", "Нотатки", "a..b"} {
		if err := ValidateAppName(name); err != nil {
			t.Errorf("%q must be valid: %v", name, err)
		}
	}
	for _, name := range []string{"", "  ", ".", "..", "../../.bashrc", "a/b", `a\b`, "/etc/passwd", "-rf", ".hidden", "a\x00b", "a\nb"} {
		if err := ValidateAppName(name); err == nil {
			t.Errorf("%q must be rejected", name)
		}
	}
}

func TestIsWithin(t *testing.T) {
	root := t.TempDir()
	store := filepath.Join(root, "store")
	if err := os.Mkdir(store, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(store, link); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		dir, path string
		want      bool
	}{
		{store, filepath.Join(store, "a"), true},
		{link, filepath.Join(store, "a"), true},
		{store, store, false},
		{store, store + "-old/a", false},
		{store, filepath.Join(root, "a"), false},
		{"", "/a", false},
	} {
		if got := IsWithin(c.dir, c.path); got != c.want {
			t.Errorf("IsWithin(%q, %q) = %v", c.dir, c.path, got)
		}
	}
}

func TestWriteFileAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	for _, body := range []string{"a long first version", "short"} {
		if err := WriteFileAtomic(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(path); string(got) != body {
			t.Errorf("got %q, want %q", got, body)
		}
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode = %o", fi.Mode().Perm())
	}
}

func TestCopyFileOntoItself(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := CopyFile(path, path); err == nil {
		t.Error("copying a file onto itself must fail")
	}
	if got, _ := os.ReadFile(path); string(got) != "data" {
		t.Errorf("source was damaged: %q", got)
	}
}
