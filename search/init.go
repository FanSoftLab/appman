// Package search provides interactive fuzzy search for AppImages in the Appman index.
// It fetches the index from the configured mirror, presents a fuzzy finder interface
// for users to discover and select applications, and displays detailed information
// including summaries, maintainers, and installation commands.
package search

import (
	"os"

	"github.com/withmandala/go-log"
)

var logger = log.New(os.Stdout)
