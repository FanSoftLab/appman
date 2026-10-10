// Package helpers provides tests for package initialization.
package helpers

import (
	"testing"
)

func TestLoggerInitialization(t *testing.T) {
	// The logger is initialized in init.go as a package variable
	// We can test that it's not nil after package initialization
	if logger == nil {
		t.Error("Package logger should be initialized")
	}
}
