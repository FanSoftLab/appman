// Package exceptions defines sentinel errors used across the appman application.
// These errors signal specific conditions that callers can check using errors.Is().
//
// Sentinel errors:
//   - ErrSilenceRequested: Returned when a prompt is disabled because the user has requested silence (--silent/-q flag)
//   - ErrNoReleaseFound: Returned when no releases are found for an application in the catalog
//   - ErrInterrupt: Returned when the user interrupts the operation (Ctrl+C)
//   - ErrGitHubFromFlagMissing: Returned when --github flag is used without --from
//   - ErrUpToDate: Returned when an AppImage is already up to date
//   - ErrUserAborted: Returned when the user cancels an interactive prompt (e.g. fuzzy finder)
//   - ErrAlreadyInstalled: Returned when install is attempted for an app that is already present
//
// Usage:
//
//	err := appimage.Update(ctx, options, config)
//	if errors.Is(err, exceptions.ErrUpToDate) {
//	    fmt.Println("Already up to date")
//	    return nil
//	}
//	if errors.Is(err, exceptions.ErrInterrupt) {
//	    os.Exit(130)
//	}
package exceptions

import "errors"

var (
	// ErrSilenceRequested is returned when a prompt is disabled because the user has requested silence.
	ErrSilenceRequested = errors.New("cannot prompt: user requested silent mode")
	// ErrNoReleaseFound is returned when no releases are found for an application.
	ErrNoReleaseFound = errors.New("cannot install: no releases found for this application")
	// ErrInterrupt is returned when the user interrupts the operation (Ctrl+C).
	ErrInterrupt = errors.New("interrupted by user")
	// ErrGitHubFromFlagMissing is returned when --github flag is used without --from.
	ErrGitHubFromFlagMissing = errors.New("cannot install: --github requires --from owner/repo")
	// ErrUpToDate is returned when an AppImage is already up to date.
	ErrUpToDate = errors.New("already up to date")
	// ErrUserAborted is returned when the user cancels an interactive prompt (e.g. fuzzy finder).
	ErrUserAborted = errors.New("cancelled by user")
	// ErrAlreadyInstalled is returned when install is attempted for an app that is already present.
	ErrAlreadyInstalled = errors.New("cannot install: application already installed")
)
