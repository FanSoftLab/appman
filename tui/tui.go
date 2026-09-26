// Package tui provides terminal UI utilities for the appman application.
// It includes colorized output functions (Yellow, Green, Blue, Red) for consistent
// visual feedback across the CLI, and custom help templates for the urfave/cli framework.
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

// var red = color.New(color.FgRed).SprintFunc()
