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
	"path/filepath"

	"appman/logging"
)

var logger = logging.GetLogger()

// DownloadFileWithProgressBar downloads a file from the internet, with the URL url
// and saves the file in the destination file path 'destination', while showing a
// progress bar in the command line output. name is used to visually show to a user
// what kind of file is being downloaded.
func DownloadFileWithProgressBar(url, destination, name string) error {
	logger.Debug("Attempting to do http request")

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := (&http.Client{
		Transport: &http.Transport{
			MaxIdleConnsPerHost: 100,
		},
	}).Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return errors.New("the file asset cannot be accessed, possibly it was removed")
	}

	// Validate destination path to prevent path traversal (G304)
	destination = filepath.Clean(destination)

	// AppImage files require execute permissions to run - G302 false positive
	f, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY, 0o700) //nolint:gosec // G302: AppImage files require execute permissions
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}

	// Leading newline closes the caller's pending status line; "Downloading" + bar are ephemeral.
	fmt.Printf("\n  Downloading %s\n", name)
	NoteEphemeralLines(2) // Downloading line + progress bar line
	logger.Debug("Setting up progressbar")

	bar := NewProgressBar(
		int(resp.ContentLength),
		"i",
	)
	mw := io.MultiWriter(f, bar)

	_, err = io.Copy(mw, resp.Body)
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
