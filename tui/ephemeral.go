package tui

import (
	"fmt"
	"sync"
)

var (
	ephemeralMu    sync.Mutex
	ephemeralLines int
)

// NoteEphemeralLines records terminal lines that should be erased later
// (download progress, temporary status bars) so the final upgrade row stays clean.
func NoteEphemeralLines(n int) {
	if n <= 0 {
		return
	}
	ephemeralMu.Lock()
	ephemeralLines += n
	ephemeralMu.Unlock()
}

// ClearEphemeralOutput moves the cursor up and clears recorded ephemeral lines.
// It returns how many lines it cleared.
func ClearEphemeralOutput() int {
	ephemeralMu.Lock()
	n := ephemeralLines
	ephemeralLines = 0
	ephemeralMu.Unlock()
	for i := 0; i < n; i++ {
		// up one line, clear entire line, return to column 0
		fmt.Print("\033[1A\033[2K\r")
	}
	return n
}

// ResetEphemeralLines drops the counter without clearing the screen.
func ResetEphemeralLines() {
	ephemeralMu.Lock()
	ephemeralLines = 0
	ephemeralMu.Unlock()
}
