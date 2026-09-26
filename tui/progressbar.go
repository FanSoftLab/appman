// Package tui provides terminal UI utilities for the appman application.
// It includes colorized output functions (Yellow, Green, Blue, Red) for consistent
// visual feedback across the CLI, custom help templates for the urfave/cli framework,
// and a file download function with progress bar display.
package tui

import (
	"fmt"

	"github.com/schollz/progressbar/v3"
)

// NewProgressBar creates a new dynamic progressbar instance.
func NewProgressBar(length int, category string) *progressbar.ProgressBar {
	color := "green"
	if category == "remove" {
		color = "red"
	}

	return progressbar.NewOptions(length,
		progressbar.OptionEnableColorCodes(true),
		progressbar.OptionShowBytes(true),
		progressbar.OptionSetWidth(20),
		progressbar.OptionSetDescription(
			fmt.Sprintf("[cyan][%s][reset]: ", category)),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        fmt.Sprintf("[%s]=[reset]", color),
			SaucerHead:    fmt.Sprintf("[%s]>[reset]", color),
			SaucerPadding: " ",
			BarStart:      "[",
			BarEnd:        "]",
		}))
}
