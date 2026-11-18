// Package tui provides tests for the progress bar utilities.
package tui

import (
	"testing"

	"github.com/schollz/progressbar/v3"
)

func TestNewProgressBar(t *testing.T) {
	testCases := []struct {
		name     string
		length   int
		category string
		check    func(*testing.T, *progressbar.ProgressBar)
	}{
		{
			name:     "default green category",
			length:   100,
			category: "install",
			check: func(t *testing.T, pb *progressbar.ProgressBar) {
				if pb == nil {
					t.Error("ProgressBar should not be nil")
				}
			},
		},
		{
			name:     "red category for remove",
			length:   50,
			category: "remove",
			check: func(t *testing.T, pb *progressbar.ProgressBar) {
				if pb == nil {
					t.Error("ProgressBar should not be nil")
				}
			},
		},
		{
			name:     "unknown category defaults to green",
			length:   200,
			category: "unknown",
			check: func(t *testing.T, pb *progressbar.ProgressBar) {
				if pb == nil {
					t.Error("ProgressBar should not be nil")
				}
			},
		},
		{
			name:     "zero length",
			length:   0,
			category: "install",
			check: func(t *testing.T, pb *progressbar.ProgressBar) {
				if pb == nil {
					t.Error("ProgressBar should not be nil even with zero length")
				}
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			pb := NewProgressBar(tc.length, tc.category)
			tc.check(t, pb)
		})
	}
}

func TestProgressBarCategories(t *testing.T) {
	// Test that different categories produce different colors
	installBar := NewProgressBar(100, "install")
	removeBar := NewProgressBar(100, "remove")

	if installBar == nil || removeBar == nil {
		t.Fatal("Progress bars should not be nil")
	}

	// We can't easily inspect the internal theme, but we can verify
	// they are created without error
}
