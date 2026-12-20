package tui

import (
	"fmt"
	"sync"
)

// A pending row is a status line printed without a newline ("… app checking")
// that the caller later replaces with a result. Code that prints while a row
// is pending must call BreakPending first, so the caller knows the row is no
// longer on the cursor line and must not be erased in place.

var (
	pendingMu     sync.Mutex
	pendingOpen   bool
	pendingBroken bool
)

// BeginPending marks that a pending row has just been printed.
func BeginPending() {
	pendingMu.Lock()
	pendingOpen, pendingBroken = true, false
	pendingMu.Unlock()
}

// BreakPending ends the pending row with a newline, if one is open.
// Call it before printing output that is not counted with NoteEphemeralLines.
func BreakPending() {
	pendingMu.Lock()
	defer pendingMu.Unlock()
	if pendingOpen {
		fmt.Println()
		pendingOpen, pendingBroken = false, true
	}
}

// EndPending closes the pending row and reports whether other output broke it.
func EndPending() (broken bool) {
	pendingMu.Lock()
	defer pendingMu.Unlock()
	broken = pendingBroken
	pendingOpen, pendingBroken = false, false
	return broken
}
