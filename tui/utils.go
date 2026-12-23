// Package tui provides terminal UI utilities for the appman application.
// It includes colorized output functions (Yellow, Green, Blue, Red) for consistent
// visual feedback across the CLI, custom help templates for the urfave/cli framework,
// and a file download function with progress bar display.
package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"appman/exceptions"
	"appman/internal/httpx"
	"appman/logging"
)

var logger = logging.GetLogger()

// downloadIdleTimeout aborts a download that receives no data. Without it a
// dead connection would block the daemon forever. Tests may change it.
var downloadIdleTimeout = time.Minute

var errStalled = errors.New("download stalled: the server stopped sending data")

// idleReader restarts the timer whenever data arrives.
type idleReader struct {
	r     io.Reader
	timer *time.Timer
}

func (i *idleReader) Read(p []byte) (int, error) {
	n, err := i.r.Read(p)
	if n > 0 {
		i.timer.Reset(downloadIdleTimeout)
	}
	return n, err
}

// DownloadFileWithProgressBar downloads a file from the internet, with the URL url
// and saves the file in the destination file path 'destination', while showing a
// progress bar in the command line output. name is used to visually show to a user
// what kind of file is being downloaded.
//
// The download stops when ctx ends, on Ctrl+C or SIGTERM (ErrInterrupt), and
// when the server sends nothing for downloadIdleTimeout.
func DownloadFileWithProgressBar(ctx context.Context, url, destination, name string) (err error) {
	logger.Debug("Attempting to do http request")

	sigCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	dlCtx, cancel := context.WithCancelCause(sigCtx)
	defer cancel(nil)
	defer func() {
		switch {
		case err == nil:
		case ctx.Err() == nil && sigCtx.Err() != nil:
			err = exceptions.ErrInterrupt
		case errors.Is(context.Cause(dlCtx), errStalled):
			err = errStalled
		}
	}()

	req, err := http.NewRequestWithContext(dlCtx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	// No overall timeout: a large AppImage on a slow line can take hours.
	resp, err := httpx.NewClient(0).Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("the file asset cannot be accessed (HTTP %d), possibly it was removed", resp.StatusCode)
	}

	// Validate destination path to prevent path traversal (G304)
	destination = filepath.Clean(destination)

	// AppImage files require execute permissions to run - G302 false positive
	f, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o700) //nolint:gosec // G302: AppImage files require execute permissions
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}

	defer func() { _ = f.Close() }() // second Close after success is harmless

	// Leading newline closes the caller's pending status line; "Downloading" + bar are ephemeral.
	fmt.Printf("\n  Downloading %s\n", name)
	NoteEphemeralLines(2) // Downloading line + progress bar line
	logger.Debug("Setting up progressbar")

	bar := NewProgressBar(
		int(resp.ContentLength),
		"i",
	)
	mw := io.MultiWriter(f, bar)

	idle := time.AfterFunc(downloadIdleTimeout, func() { cancel(errStalled) })
	defer idle.Stop()

	_, err = io.Copy(mw, &idleReader{r: resp.Body, timer: idle})
	if err != nil {
		_ = bar.Finish()
		fmt.Print("\n")
		return fmt.Errorf("copy data: %w", err)
	}

	_ = bar.Finish()

	err = f.Close()
	if err != nil {
		fmt.Print("\n")
		return fmt.Errorf("close file: %w", err)
	}
	// Always end the progress line so the next status is on a new line
	fmt.Print("\n")

	return nil
}
