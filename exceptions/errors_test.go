// Package exceptions provides tests for sentinel errors.
package exceptions

import (
	"errors"
	"fmt"
	"testing"
)

func TestSentinelErrorsExist(t *testing.T) {
	if ErrSilenceRequested == nil {
		t.Error("ErrSilenceRequested should not be nil")
	}
	if ErrNoReleaseFound == nil {
		t.Error("ErrNoReleaseFound should not be nil")
	}
	if ErrInterrupt == nil {
		t.Error("ErrInterrupt should not be nil")
	}
	if ErrGitHubFromFlagMissing == nil {
		t.Error("ErrGitHubFromFlagMissing should not be nil")
	}
	if ErrUpToDate == nil {
		t.Error("ErrUpToDate should not be nil")
	}
	if ErrUserAborted == nil {
		t.Error("ErrUserAborted should not be nil")
	}
	if ErrAlreadyInstalled == nil {
		t.Error("ErrAlreadyInstalled should not be nil")
	}
}

func TestSentinelErrorsAreUnique(t *testing.T) {
	errs := []error{
		ErrSilenceRequested,
		ErrNoReleaseFound,
		ErrInterrupt,
		ErrGitHubFromFlagMissing,
		ErrUpToDate,
		ErrUserAborted,
		ErrAlreadyInstalled,
	}

	for i, err1 := range errs {
		for j, err2 := range errs {
			if i != j && errors.Is(err1, err2) {
				t.Errorf("Error %d (%v) should not match error %d (%v)", i, err1, j, err2)
			}
		}
	}
}

func TestErrorsIsMatching(t *testing.T) {
	testCases := []struct {
		name     string
		err      error
		target   error
		expected bool
	}{
		{"ErrSilenceRequested matches itself", ErrSilenceRequested, ErrSilenceRequested, true},
		{"ErrNoReleaseFound matches itself", ErrNoReleaseFound, ErrNoReleaseFound, true},
		{"ErrInterrupt matches itself", ErrInterrupt, ErrInterrupt, true},
		{"ErrGitHubFromFlagMissing matches itself", ErrGitHubFromFlagMissing, ErrGitHubFromFlagMissing, true},
		{"ErrUpToDate matches itself", ErrUpToDate, ErrUpToDate, true},
		{"ErrUserAborted matches itself", ErrUserAborted, ErrUserAborted, true},
		{"ErrAlreadyInstalled matches itself", ErrAlreadyInstalled, ErrAlreadyInstalled, true},
		{"ErrSilenceRequested does not match ErrNoReleaseFound", ErrSilenceRequested, ErrNoReleaseFound, false},
		{"ErrInterrupt does not match ErrUpToDate", ErrInterrupt, ErrUpToDate, false},
		{"Wrapped ErrInterrupt matches", wrapError(ErrInterrupt), ErrInterrupt, true},
		{"Wrapped ErrUpToDate matches", wrapError(ErrUpToDate), ErrUpToDate, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := errors.Is(tc.err, tc.target)
			if result != tc.expected {
				t.Errorf("errors.Is(%v, %v) = %v, want %v", tc.err, tc.target, result, tc.expected)
			}
		})
	}
}

func wrapError(err error) error {
	return fmt.Errorf("wrapped: %w", err)
}

func TestErrorMessages(t *testing.T) {
	testCases := []struct {
		err      error
		contains string
	}{
		{ErrSilenceRequested, "silent"},
		{ErrNoReleaseFound, "releases"},
		{ErrInterrupt, "interrupt"},
		{ErrGitHubFromFlagMissing, "github"},
		{ErrUpToDate, "up to date"},
		{ErrUserAborted, "cancelled"},
		{ErrAlreadyInstalled, "already installed"},
	}

	for _, tc := range testCases {
		t.Run(tc.contains, func(t *testing.T) {
			msg := tc.err.Error()
			if !contains(msg, tc.contains) {
				t.Errorf("Error message %q does not contain %q", msg, tc.contains)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
