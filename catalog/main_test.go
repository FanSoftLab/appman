package catalog

import (
	"os"
	"testing"

	"appman/internal/indexcache"
)

// TestMain keeps the catalog index cache out of the user's ~/.cache during tests.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "appman-catalog-test-*")
	if err != nil {
		panic(err)
	}
	indexcache.Dir = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
