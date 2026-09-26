// Package exceptions defines sentinel errors used across the appman application.
// These errors signal specific conditions that callers can check using errors.Is().
package exceptions

import "errors"

var (
	// ErrSilenceRequested is returned when a prompt is disabled because the user has requested silence.
	ErrSilenceRequested = errors.New("prompt is disabled because user has requested silence")
	// ErrNoReleaseFound is returned when no releases are found for an application.
	ErrNoReleaseFound = errors.New("could not find any releases")
	// ErrInterrupt is returned when the user interrupts the operation (Ctrl+C).
	ErrInterrupt = errors.New("interrupt")
	// ErrGitHubFromFlagMissing is returned when --github flag is used without --from.
	ErrGitHubFromFlagMissing = errors.New("github from flag missing")
	// ErrUpToDate is returned when an AppImage is already up to date.
	ErrUpToDate = errors.New("up to date")
)
