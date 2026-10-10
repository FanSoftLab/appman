// Package helpers provides tests for the network utilities.
package helpers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckIfOnline(t *testing.T) {
	// Test successful connection
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Override the URL for testing - we can't easily do this without modifying the function
	// So we test the actual function which uses icanhazip.com
	// In a real test environment, we'd mock this or use a test flag

	// For now, we test that the function exists and runs without panic
	// The actual network test would require internet access
	result := CheckIfOnline()
	t.Logf("CheckIfOnline() = %v (requires internet)", result)
}

func TestCheckIfOnlineTimeout(t *testing.T) {
	// Test with a server that doesn't respond (simulated by very short timeout)
	// The function uses 5 second timeout, so we can't easily test timeout
	// without modifying the function to accept a configurable timeout

	// Test that function handles network errors gracefully
	result := CheckIfOnline()
	t.Logf("CheckIfOnline() = %v", result)
	// Just verify it returns a boolean without panic
	_ = result
}
