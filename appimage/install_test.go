package appimage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"appman/config"
	"appman/exceptions"
	"appman/types"

	"github.com/adrg/xdg"
)

// TestMain lets the test binary act as an AppImage: it is a real ELF file and
// answers --appimage-extract.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "--appimage-extract" {
		fakeExtract()
		os.Exit(0)
	}
	// Child processes built with -race sleep one second on exit by default.
	_ = os.Setenv("GORACE", "atexit_sleep_ms=0")
	os.Exit(m.Run())
}

func fakeExtract() {
	if mark := os.Getenv("FAKE_APPIMAGE_MARK"); mark != "" {
		_ = os.WriteFile(mark, nil, 0o600)
	}
	_ = os.MkdirAll("squashfs-root", 0o755)
	_ = os.WriteFile("squashfs-root/app.desktop", []byte("[Desktop Entry]\nName=App\nExec=app %U\n"+
		"DBusActivatable=true\nActions=new;\n\n[Desktop Action new]\nName=New\nExec=app --new-window\n"), 0o600)
	_ = os.Symlink("../../secret", "squashfs-root/escape")
	_ = os.Symlink("..", "squashfs-root/up")
	_ = os.Symlink("loop", "squashfs-root/loop")
}

// newStore returns a config below a temporary HOME.
func newStore(t *testing.T) config.Store {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(name, filepath.Join(home, name))
	}
	xdg.Reload()
	t.Cleanup(xdg.Reload)
	store := filepath.Join(home, "apps")
	return config.Store{
		LocalStore: store,
		IconStore:  filepath.Join(store, "icons"),
		IndexStore: filepath.Join(store, "index"),
		Integrate:  config.IntegrateNever,
	}
}

// fakeAppImage copies the test binary to dir/name.
func fakeAppImage(t *testing.T, dir, name string) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, data, 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func storeFiles(t *testing.T, cfg config.Store) []string {
	t.Helper()
	entries, err := os.ReadDir(cfg.LocalStore)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}

func opts(name, from string) types.InstallOptions {
	return types.InstallOptions{Name: name, Executable: name, From: from, Silent: true, SkipIntegrate: true}
}

func mustInstall(t *testing.T, cfg config.Store, name, from string) *AppImage {
	t.Helper()
	if err := Install(context.Background(), opts(name, from), cfg); err != nil {
		t.Fatal(err)
	}
	app, err := loadAppFromIndex(types.Options{Executable: name}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func TestInstallAndRemove(t *testing.T) {
	cfg := newStore(t)
	app := mustInstall(t, cfg, "myapp", fakeAppImage(t, t.TempDir(), "My-1.0.AppImage"))

	link := filepath.Join(binDirPath(), "myapp")
	if target, err := os.Readlink(link); err != nil || target != app.Filepath {
		t.Errorf("link = %q, %v", target, err)
	}
	if fi, err := os.Stat(app.Filepath); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("AppImage mode: %v, %v", fi, err)
	}
	if got := storeFiles(t, cfg); !slices.Equal(got, []string{"My-1.0.AppImage"}) {
		t.Errorf("store = %v", got)
	}

	// A different case finds the app and must remove its link as well.
	if err := Remove(types.RemoveOptions{Executable: "MyApp", Yes: true}, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Error("link was not removed")
	}
	if got := storeFiles(t, cfg); len(got) != 0 {
		t.Errorf("store = %v", got)
	}
}

func TestInstallRejectsPathTraversal(t *testing.T) {
	cfg := newStore(t)
	src := fakeAppImage(t, t.TempDir(), "a.AppImage")
	if err := Install(context.Background(), opts("../../.bashrc", src), cfg); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := os.Lstat(filepath.Join(xdg.Home, ".bashrc")); !os.IsNotExist(err) {
		t.Error("file was created outside the store")
	}
}

func TestInstallFileAlreadyInStore(t *testing.T) {
	cfg := newStore(t)

	// A rejected file must survive: it belongs to the user.
	bad := filepath.Join(cfg.LocalStore, "bad.AppImage")
	if err := os.MkdirAll(cfg.LocalStore, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("not an AppImage"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Install(context.Background(), opts("bad", bad), cfg); err == nil {
		t.Error("expected an error")
	}
	if got, _ := os.ReadFile(bad); string(got) != "not an AppImage" {
		t.Errorf("source was damaged: %q", got)
	}

	good := fakeAppImage(t, cfg.LocalStore, "good.AppImage")
	before, _ := os.Stat(good)
	mustInstall(t, cfg, "good", good)
	if after, err := os.Stat(good); err != nil || after.Size() != before.Size() {
		t.Errorf("source was damaged: %v", err)
	}
}

func TestInstallRollsBackOnForeignBinFile(t *testing.T) {
	cfg := newStore(t)
	if err := os.MkdirAll(binDirPath(), 0o755); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(binDirPath(), "tool")
	if err := os.WriteFile(foreign, []byte("mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Install(context.Background(), opts("tool", fakeAppImage(t, t.TempDir(), "t.AppImage")), cfg); err == nil {
		t.Fatal("expected an error")
	}
	if got, _ := os.ReadFile(foreign); string(got) != "mine" {
		t.Error("foreign file was changed")
	}
	if got := storeFiles(t, cfg); len(got) != 0 {
		t.Errorf("leftovers in store: %v", got)
	}
	if apps, _ := List(cfg); len(apps) != 0 {
		t.Errorf("leftovers in index: %v", apps)
	}
}

func TestSameFileNameOfTwoApps(t *testing.T) {
	cfg := newStore(t)
	a := mustInstall(t, cfg, "one", fakeAppImage(t, t.TempDir(), "app-x86_64.AppImage"))
	b := mustInstall(t, cfg, "two", fakeAppImage(t, t.TempDir(), "app-x86_64.AppImage"))
	if a.Filepath == b.Filepath {
		t.Errorf("both apps use %s", a.Filepath)
	}
}

func TestUpdateInPlace(t *testing.T) {
	cfg := newStore(t)
	old := mustInstall(t, cfg, "app", fakeAppImage(t, t.TempDir(), "app-1.0.AppImage"))
	oldPath := old.Filepath

	// A failed update keeps the installed version.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html>login page</html>"))
	}))
	defer server.Close()
	o := opts("app", server.URL+"/app-2.0.AppImage")
	o.Version = "2.0"
	if _, err := UpdateInPlace(context.Background(), o, cfg, old); err == nil {
		t.Fatal("expected an error")
	}
	if got := storeFiles(t, cfg); !slices.Equal(got, []string{"app-1.0.AppImage"}) {
		t.Fatalf("store after failure = %v", got)
	}

	o.From = fakeAppImage(t, t.TempDir(), "app-2.0.AppImage")
	updated, err := UpdateInPlace(context.Background(), o, cfg, old)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Version != "2.0" || updated.Filepath == oldPath {
		t.Errorf("updated = %+v", updated)
	}
	if got := storeFiles(t, cfg); !slices.Equal(got, []string{"app-2.0.AppImage"}) {
		t.Errorf("store = %v", got)
	}
}

func TestUpdateReportsCheckFailure(t *testing.T) {
	cfg := newStore(t)
	mustInstall(t, cfg, "app", fakeAppImage(t, t.TempDir(), "app.AppImage"))
	app, _ := loadAppFromIndex(types.Options{Executable: "app"}, cfg)
	app.Source = Source{Identifier: SourceAppmanIndex, Meta: SourceMetadata{Slug: "app"}}
	if err := writeIndexFile(app, opts("app", ""), cfg); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	cfg.Mirror = server.URL + "/%s/core.json"

	_, err := update(context.Background(), types.Options{Name: "app", Executable: "app", Silent: true}, cfg)
	if err == nil || errors.Is(err, exceptions.ErrUpToDate) {
		t.Errorf("a failed check must not look like \"up to date\": %v", err)
	}
}

func TestCleanupKeepsRealApps(t *testing.T) {
	cfg := newStore(t)
	names := []string{"tempo-1.0.AppImage", "temp.AppImage", "temp1234567890.AppImage", tempPrefix + "1.AppImage", tempPrefix + "new.AppImage"}
	if err := os.MkdirAll(cfg.LocalStore, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		p := filepath.Join(cfg.LocalStore, n)
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(n, "new") {
			old := time.Now().Add(-2 * orphanAge)
			if err := os.Chtimes(p, old, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	cleanupOrphanTempAppImages(cfg)
	want := []string{tempPrefix + "new.AppImage", "temp.AppImage", "tempo-1.0.AppImage"}
	if got := storeFiles(t, cfg); !slices.Equal(got, want) {
		t.Errorf("left %v, want %v", got, want)
	}
}

func TestListSkipsDamagedIndex(t *testing.T) {
	cfg := newStore(t)
	if apps, err := List(cfg); err != nil || len(apps) != 0 {
		t.Errorf("missing store: %v, %v", apps, err)
	}
	if err := os.MkdirAll(cfg.IndexStore, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"ok.json": `{"executable":"ok"}`, "bad.json": "{", "note.txt": "x"} {
		if err := os.WriteFile(filepath.Join(cfg.IndexStore, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	apps, err := List(cfg)
	if err != nil || len(apps) != 1 || apps[0].Executable != "ok" {
		t.Errorf("got %v, %v", apps, err)
	}
}

// An ELF file without .upd_info used to crash with a nil pointer.
func TestUpdateInformationMissing(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if info, err := readUpdateInfo(self); info != "" || err != nil {
		t.Errorf("got %q, %v", info, err)
	}
}

func TestExtractStaysInsideImage(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	app := AppImage{Filepath: self}
	parent := t.TempDir()
	if err := os.WriteFile(filepath.Join(parent, "secret"), []byte("s"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"escape", "loop", "up/../secret", "up/secret", "../../secret"} {
		dir, err := os.MkdirTemp(parent, "x")
		if err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(dir, "secret"), []byte("s"), 0o600)
		if got := app.Extract(dir, rel); got != "" {
			t.Errorf("Extract(%q) = %q", rel, got)
		}
	}
	if got := app.Extract(t.TempDir(), "*.desktop"); filepath.Base(got) != "app.desktop" {
		t.Errorf("regular file: %q", got)
	}
}

func TestDesktopExec(t *testing.T) {
	for in, want := range map[string]string{
		"/home/u/.local/bin/app":    "/home/u/.local/bin/app",
		"/home/u/.local/bin/my app": `"/home/u/.local/bin/my app"`,
		"/b/a$b":                    `"/b/a\$b"`,
		"/b/100%":                   "/b/100%%",
	} {
		if got := desktopExec(in); got != want {
			t.Errorf("desktopExec(%q) = %s, want %s", in, got, want)
		}
	}
}

// TestUpgradeFromCatalog runs the whole path: check, download, replace.
func TestUpgradeFromCatalog(t *testing.T) {
	cfg := newStore(t)
	mustInstall(t, cfg, "app", fakeAppImage(t, t.TempDir(), "app-1.0.AppImage"))
	app, err := loadAppFromIndex(types.Options{Executable: "app"}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	app.Source = Source{Identifier: SourceAppmanIndex, Meta: SourceMetadata{Slug: "app"}}
	app.Version = "1.0"
	if err := writeIndexFile(app, opts("app", ""), cfg); err != nil {
		t.Fatal(err)
	}

	newFile := fakeAppImage(t, t.TempDir(), "app-2.0.AppImage")
	var checks, downloads atomic.Int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".AppImage") {
			downloads.Add(1)
			http.ServeFile(w, r, newFile)
			return
		}
		checks.Add(1)
		_, _ = fmt.Fprintf(w, `{"owner":"o","source":{"type":"github","url":"u"},"0":{"id":1,"prerelease":false,
			"tag":"2.0","published_at":"2026-01-01","assets":{"1":{"name":"app-2.0.AppImage","download":"%s/app-2.0.AppImage","size":"1 MB"}}}}`, server.URL)
	}))
	defer server.Close()
	cfg.Mirror = server.URL + "/%s/core.json"

	if _, err := Upgrade(context.Background(), cfg, true, false); err != nil {
		t.Fatal(err)
	}
	if checks.Load() != 1 || downloads.Load() != 1 {
		t.Errorf("checks = %d, downloads = %d, want 1 and 1", checks.Load(), downloads.Load())
	}
	got, err := loadAppFromIndex(types.Options{Executable: "app"}, cfg)
	if err != nil || got.Version != "2.0" {
		t.Errorf("got %+v, %v", got, err)
	}
	if files := storeFiles(t, cfg); !slices.Equal(files, []string{"app-2.0.AppImage"}) {
		t.Errorf("store = %v", files)
	}
	if target, _ := os.Readlink(filepath.Join(binDirPath(), "app")); target != got.Filepath {
		t.Errorf("link points to %q", target)
	}
}

func TestSameAssetFamily(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"nvim-linux-x86_64.appimage", "nvim-linux-x86_64.appimage", true},
		{"App-2.0.AppImage", "app_1.0.AppImage", true},
		{"other-2.0.AppImage", "app-1.0.AppImage", false},
		{"", "", false},
		{"app-2.0.AppImage", "", false},
	} {
		if got := sameAssetFamily(c.a, c.b); got != c.want {
			t.Errorf("sameAssetFamily(%q, %q) = %v", c.a, c.b, got)
		}
	}
}
