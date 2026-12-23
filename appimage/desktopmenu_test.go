package appimage

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"appman/config"
	"appman/types"
)

func installIntegrated(t *testing.T, cfg config.Store) error {
	t.Helper()
	o := opts("myapp", fakeAppImage(t, t.TempDir(), "My-1.0.AppImage"))
	o.SkipIntegrate, o.ForceIntegrate = false, true
	return Install(context.Background(), o, cfg)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestMenuEntryLifecycle(t *testing.T) {
	cfg := newStore(t)
	cfg.Integrate = config.IntegrateAlways
	if err := installIntegrated(t, cfg); err != nil {
		t.Fatal(err)
	}

	entry := menuEntryPath("myapp")
	data, err := os.ReadFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), appmanIDKey+"=myapp") {
		t.Errorf("entry has no ID:\n%s", data)
	}
	if exists(filepath.Join(filepath.Dir(entry), "defaults.list")) {
		t.Error("the install changed the default apps")
	}

	if err := Remove(types.RemoveOptions{Executable: "myapp", Yes: true}, cfg); err != nil {
		t.Fatal(err)
	}
	if exists(entry) || exists(filepath.Join(cfg.LocalStore, "desktop", "myapp.desktop")) {
		t.Error("the menu entry was not removed")
	}
}

func TestRemoveFindsUnrecordedMenuEntry(t *testing.T) {
	cfg := newStore(t)
	mustInstall(t, cfg, "myapp", fakeAppImage(t, t.TempDir(), "My-1.0.AppImage"))
	src := filepath.Join(t.TempDir(), "x.desktop")

	for text, wantKept := range map[string]bool{
		"[Desktop Entry]\nX-Appman-Id=myapp\n":                                    false,
		"[Desktop Entry]\nTryExec=" + filepath.Join(binDirPath(), "myapp") + "\n": false,
		"[Desktop Entry]\nName=Mine\nExec=other\n":                                true,
	} {
		if err := os.WriteFile(src, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := installMenuEntry(src, "myapp"); err != nil {
			t.Fatal(err)
		}
		if err := removeMenuEntry("myapp"); err != nil {
			t.Fatal(err)
		}
		if got := exists(menuEntryPath("myapp")); got != wantKept {
			t.Errorf("%q: kept = %v, want %v", text, got, wantKept)
		}
	}
}

func TestRemoveReportsFailureAndKeepsIndex(t *testing.T) {
	cfg := newStore(t)
	app := mustInstall(t, cfg, "myapp", fakeAppImage(t, t.TempDir(), "My-1.0.AppImage"))

	// A directory with content cannot be deleted like a file, even by root.
	if err := os.Remove(app.Filepath); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(app.Filepath, "x"), 0o755); err != nil {
		t.Fatal(err)
	}

	remove := func() error {
		return Remove(types.RemoveOptions{Executable: "myapp", Yes: true}, cfg)
	}
	if err := remove(); err == nil || !strings.Contains(err.Error(), app.Filepath) {
		t.Fatalf("err = %v", err)
	}
	if !exists(filepath.Join(cfg.IndexStore, "myapp.json")) {
		t.Fatal("the index entry is gone")
	}

	if err := os.RemoveAll(app.Filepath); err != nil {
		t.Fatal(err)
	}
	if err := remove(); err != nil {
		t.Errorf("second attempt: %v", err)
	}
}

func TestFailedInstallLeavesNoMenuEntry(t *testing.T) {
	cfg := newStore(t)
	cfg.Integrate = config.IntegrateAlways

	if os.Geteuid() == 0 {
		t.Skip("root can write to a read-only directory")
	}

	// The index is written last, so a read-only index directory fails there.
	if err := os.MkdirAll(cfg.IndexStore, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(cfg.IndexStore, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(cfg.IndexStore, 0o700) })
	if err := installIntegrated(t, cfg); err == nil {
		t.Fatal("expected an error")
	} else if !strings.Contains(err.Error(), "write index file") {
		t.Fatalf("failed too early: %v", err)
	}
	if exists(menuEntryPath("myapp")) || exists(filepath.Join(cfg.LocalStore, "desktop", "myapp.desktop")) {
		t.Error("a menu entry was left behind")
	}
}
