// Package tui provides tests for the utility functions.
package tui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fatih/color"
)

func TestColorFunctions(t *testing.T) {
	// Tests do not run in a terminal, so color is off by default.
	prev := color.NoColor
	color.NoColor = false
	t.Cleanup(func() { color.NoColor = prev })

	testCases := []struct {
		name      string
		colorFunc func(a ...interface{}) string
		input     string
		contains  string
	}{
		{"Yellow", Yellow, "test", "test"},
		{"Green", Green, "test", "test"},
		{"Blue", Blue, "test", "test"},
		{"Red", Red, "test", "test"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.colorFunc(tc.input)
			// Color functions wrap with ANSI codes, so input should be contained
			if !contains(result, tc.contains) {
				t.Errorf("%s(%q) = %q, should contain %q", tc.name, tc.input, result, tc.contains)
			}
			// Result should be longer than input due to ANSI codes
			if len(result) <= len(tc.input) {
				t.Errorf("%s(%q) = %q, expected ANSI codes to increase length", tc.name, tc.input, result)
			}
		})
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestDownloadFileWithProgressBar(t *testing.T) {
	// Create a test HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Length", "12")
		w.Write([]byte("test content"))
	}))
	defer server.Close()

	// Test successful download
	tempDir := t.TempDir()
	dest := filepath.Join(tempDir, "test.AppImage")

	err := DownloadFileWithProgressBar(context.Background(), server.URL, dest, "Test AppImage")
	if err != nil {
		t.Fatalf("DownloadFileWithProgressBar failed: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(dest); os.IsNotExist(err) {
		t.Error("Downloaded file was not created")
	}

	// Verify content
	content, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("Failed to read downloaded file: %v", err)
	}
	if string(content) != "test content" {
		t.Errorf("Downloaded content mismatch: got %q, want %q", string(content), "test content")
	}
}

func TestDownloadFileWithProgressBarError(t *testing.T) {
	// Test 404 error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	tempDir := t.TempDir()
	dest := filepath.Join(tempDir, "test.AppImage")

	err := DownloadFileWithProgressBar(context.Background(), server.URL, dest, "Test AppImage")
	if err == nil {
		t.Error("Expected error for 404 response")
	}
	if !contains(err.Error(), "accessed") {
		t.Errorf("Error message should mention access issue: %v", err)
	}
}

func TestDownloadFileWithProgressBarInvalidURL(t *testing.T) {
	tempDir := t.TempDir()
	dest := filepath.Join(tempDir, "test.AppImage")

	err := DownloadFileWithProgressBar(context.Background(), "not-a-valid-url", dest, "Test")
	if err == nil {
		t.Error("Expected error for invalid URL")
	}
}

func TestDownloadFileWithProgressBarNetworkError(t *testing.T) {
	// Test connection refused (no server listening)
	tempDir := t.TempDir()
	dest := filepath.Join(tempDir, "test.AppImage")

	err := DownloadFileWithProgressBar(context.Background(), "http://localhost:9999/file", dest, "Test")
	if err == nil {
		t.Error("Expected error for connection refused")
	}
}

func TestDownloadStalled(t *testing.T) {
	prev := downloadIdleTimeout
	downloadIdleTimeout = 50 * time.Millisecond
	t.Cleanup(func() { downloadIdleTimeout = prev })

	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte("partial"))
		w.(http.Flusher).Flush()
		<-release
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })

	err := DownloadFileWithProgressBar(context.Background(), server.URL, filepath.Join(t.TempDir(), "f"), "x")
	if !errors.Is(err, errStalled) {
		t.Errorf("err = %v, want errStalled", err)
	}
}

func TestDownloadReplacesLongerFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("new"))
	}))
	t.Cleanup(server.Close)
	dest := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(dest, []byte("much longer old content"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := DownloadFileWithProgressBar(context.Background(), server.URL, dest, "x"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(dest); string(got) != "new" {
		t.Errorf("old bytes left in file: %q", got)
	}
}
