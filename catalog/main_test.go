package catalog

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"appman/internal/indexcache"

	"github.com/adrg/xdg"
)

// testPaths returns paths below a temporary directory, with their own settings file.
func testPaths(t *testing.T) Paths {
	t.Helper()
	paths, err := ResolvePaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	paths.ConfigDir = filepath.Join(t.TempDir(), "appman")
	paths.SettingsFile = filepath.Join(paths.ConfigDir, "catalogs.json")
	paths.LegacySettingsFile = ""
	return paths
}

// testOrigin serves an empty catalog on a local server and returns its URL.
func testOrigin(t *testing.T, name string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"format":"appman-catalog","version":1,"apps":[]}`))
	}))
	t.Cleanup(server.Close)
	return server.URL + "/" + name
}

// TestMain keeps the catalog index cache out of the user's ~/.cache during tests.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "appman-catalog-test-*")
	if err != nil {
		panic(err)
	}
	indexcache.Dir = dir
	// The settings file is in ~/.config: tests must never write to the real one.
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME"} {
		if err := os.Setenv(name, filepath.Join(dir, name)); err != nil {
			panic(err)
		}
	}
	if err := os.Setenv("HOME", dir); err != nil {
		panic(err)
	}
	xdg.Reload()
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
