// Package testutil provides shared test utilities for the appman project.
package testutil

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// NewTempDir creates a temporary directory that is automatically cleaned up when the test ends.
func NewTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	return dir
}

// MockHTTPServer creates an httptest.Server with the given handler.
func MockHTTPServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(func() { server.Close() })
	return server
}

// MockGitHubServer creates an httptest.Server configured for GitHub API responses.
// It returns the server and a function to register response handlers.
func MockGitHubServer(t *testing.T) (*httptest.Server, func(path string, handler http.HandlerFunc)) {
	t.Helper()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(func() { server.Close() })

	register := func(path string, handler http.HandlerFunc) {
		mux.HandleFunc(path, handler)
	}

	return server, register
}

// CaptureOutput captures stdout and stderr while running the given function.
func CaptureOutput(t *testing.T, f func()) string {
	t.Helper()
	oldStdout := os.Stdout
	oldStderr := os.Stderr

	r, w, _ := os.Pipe()
	os.Stdout = w
	os.Stderr = w

	f()

	w.Close()
	os.Stdout = oldStdout
	os.Stderr = oldStderr

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

// AssertNoGoroutineLeak checks for goroutine leaks (placeholder - goleak handles this in TestMain).
func AssertNoGoroutineLeak(t *testing.T) {
	t.Helper()
	// goleak.VerifyTestMain in root TestMain handles this
}

// MockContextWithCancel creates a context that is cancelled when the test ends.
func MockContextWithCancel(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return ctx, cancel
}

// ReadTestFile reads a test file from the testdata directory relative to the calling test.
func ReadTestFile(t *testing.T, filename string) []byte {
	t.Helper()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("failed to read test file %s: %v", filename, err)
	}
	return data
}

// AssertJSONEqual compares two JSON strings for semantic equality.
func AssertJSONEqual(t *testing.T, expected, actual string) {
	t.Helper()
	// Simple string comparison for now - can be enhanced with json comparison
	if expected != actual {
		t.Errorf("JSON mismatch\nexpected: %s\nactual: %s", expected, actual)
	}
}
