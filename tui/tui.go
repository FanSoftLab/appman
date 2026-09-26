// Package tui provides terminal UI utilities for the appman application.
// It includes colorized output functions for consistent visual feedback across the CLI,
// a progress bar implementation, and custom help templates for the urfave/cli framework.
//
// Color functions:
//   - Yellow, Green, Blue, Red: Return functions that colorize text
//
// Progress bar:
//   - NewProgressBar: Creates a new progress bar with the given total steps
//   - Add: Increments the progress bar
//   - Finish: Completes the progress bar
//
// Help template:
//   - AppHelpTemplate: Returns a custom help template for urfave/cli
package tui

import "github.com/fatih/color"

var (
	// Yellow returns a function that colorizes text in yellow.
	Yellow = color.New(color.FgYellow).SprintFunc()
	// Green returns a function that colorizes text in green.
	Green = color.New(color.FgGreen).SprintFunc()
	// Blue returns a function that colorizes text in blue.
	Blue = color.New(color.FgBlue).SprintFunc()
	// Red returns a function that colorizes text in red.
	Red = color.New(color.FgRed).SprintFunc()
)
