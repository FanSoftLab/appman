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

import (
	"strings"

	"github.com/fatih/color"
)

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

// PadLeft / PadRight pad s to visible width (ANSI color codes ignored).
func PadRight(s string, width int) string {
	n := VisibleWidth(s)
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}

func PadLeft(s string, width int) string {
	n := VisibleWidth(s)
	if n >= width {
		return s
	}
	return strings.Repeat(" ", width-n) + s
}

// VisibleWidth returns the number of printable runes in s, excluding ANSI escapes.
func VisibleWidth(s string) int {
	n := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			// CSI sequences end with a letter (0x40–0x7E)
			if r >= 0x40 && r <= 0x7E {
				inEsc = false
			}
			continue
		}
		if r == 0x1b {
			inEsc = true
			continue
		}
		n++
	}
	return n
}
