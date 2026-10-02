// Package exceptions defines sentinel errors used across the appman application.
// These errors signal specific conditions that callers can check using errors.Is().
//
// Sentinel errors:
//   - ErrSilenceRequested: Returned when a prompt is disabled because the user has requested silence (--silent/-q flag)
//   - ErrNoReleaseFound: Returned when no releases are found for an application in the catalog
//   - ErrInterrupt: Returned when the user interrupts the operation (Ctrl+C)
//   - ErrGitHubFromFlagMissing: Returned when --github flag is used without --from
//   - ErrUpToDate: Returned when an AppImage is already up to date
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
	ErrSilenceRequested = errors.New("prompt is disabled because user has requested silence")
	// ErrNoReleaseFound is returned when no releases are found for an application.
	ErrNoReleaseFound = errors.New("could not find any releases")
	// ErrInterrupt is returned when the user interrupts the operation (Ctrl+C).
	ErrInterrupt = errors.New("interrupt")
	// ErrGitHubFromFlagMissing is returned when --github flag is used without --from.
	ErrGitHubFromFlagMissing = errors.New("github from flag missing")
	// ErrUpToDate is returned when an AppImage is already up to date.
	ErrUpToDate = errors.New("up to date")
	// ErrUserAborted is returned when the user cancels an interactive prompt (e.g. fuzzy finder).
	ErrUserAborted = errors.New("user aborted")
	// ErrAlreadyInstalled is returned when install is attempted for an app that is already present.
	ErrAlreadyInstalled = errors.New("already installed")
)
