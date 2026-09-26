// Package search provides interactive fuzzy search for AppImages in the Appman catalog.
// It fetches the index from the configured mirror, presents a fuzzy finder interface
// for users to discover and select applications, and displays detailed information
// including summaries, maintainers, and installation commands.
//
// The search flow:
//   1. Fetch the Appman index from the configured mirror (MirrorRoot)
//   2. Present a fuzzy finder (go-fuzzyfinder) with app names and summaries
//   3. On selection, display detailed view with maintainer, links, and install command
//   4. Execute the install command if user confirms
//
// Key function:
//   - WithCli: Runs the interactive search CLI flow
//
// Example usage:
//
//	cfg, _ := config.NewAppmanDefaultConfig()
//	err := search.WithCli(cfg.MirrorRoot)
//	if err != nil {
//	    log.Fatal(err)
//	}
package search

import (
	"os"

	"github.com/withmandala/go-log"
)

var logger = log.New(os.Stdout)
