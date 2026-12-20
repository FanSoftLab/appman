// Package tui provides terminal UI utilities for the appman application.
// It includes colorized output functions for consistent visual feedback across the CLI,
// a progress bar implementation, and custom help templates for urfave/cli.
package tui

import (
	"strings"

	"github.com/fatih/color"
	"github.com/mattn/go-runewidth"
)

var (
	Yellow = color.New(color.FgYellow).SprintFunc()
	Green  = color.New(color.FgGreen).SprintFunc()
	Blue   = color.New(color.FgBlue).SprintFunc()
	Red    = color.New(color.FgRed).SprintFunc()
)

// StripANSI removes ANSI escape sequences so width can be measured on plain text.
// It handles CSI sequences (ESC [ params final), which is what color codes use,
// and two-byte escapes (ESC + one char).
func StripANSI(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	const (
		text = iota
		esc  // after ESC
		csi  // inside ESC [ ...
	)
	state := text
	for _, r := range s {
		switch state {
		case esc:
			if r == '[' {
				state = csi
			} else {
				state = text
			}
		case csi:
			if r >= 0x40 && r <= 0x7E {
				state = text
			}
		default:
			if r == 0x1b {
				state = esc
				continue
			}
			b.WriteRune(r)
		}
	}
	return b.String()
}

// VisibleWidth returns terminal cell width (CJK = 2), ignoring ANSI codes.
func VisibleWidth(s string) int {
	return runewidth.StringWidth(StripANSI(s))
}

// PadRight pads s to the given visible width (ANSI ignored for measurement).
func PadRight(s string, width int) string {
	n := VisibleWidth(s)
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}

// PadLeft pads s to the given visible width.
func PadLeft(s string, width int) string {
	n := VisibleWidth(s)
	if n >= width {
		return s
	}
	return strings.Repeat(" ", width-n) + s
}

// Truncate truncates s to max visible cells, appending "…" if needed.
func Truncate(s string, max int) string {
	if max < 1 {
		return ""
	}
	plain := StripANSI(s)
	if runewidth.StringWidth(plain) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return runewidth.Truncate(plain, max, "…")
}
