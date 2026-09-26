// Package tui provides terminal UI utilities for the appman application.
// It includes colorized output functions (Yellow, Green, Blue, Red) for consistent
// visual feedback across the CLI, custom help templates for the urfave/cli framework,
// and a file download function with progress bar display.
package tui

import "fmt"

// AppHelpTemplate returns a custom help template for the urfave/cli framework.
// It uses the tui color functions for consistent styling of the help output.
func AppHelpTemplate() string {
	return fmt.Sprintf(`
%s - {{.Usage}}

Usage:
   %s {{if .VisibleFlags}}[global options]{{end}}{{if .Commands}} command [command options]{{end}} {{if .ArgsUsage}}{{.ArgsUsage}}{{else}}[arguments...]{{end}}
   {{if len .Authors}}
Author:
   {{range .Authors}}{{ . }}, {{end}}
   {{end}}{{if .Commands}}
Commands:
{{range .Commands}}{{if not .Hidden}}   %s{{ "\t"}}{{.Usage}}{{ "\n" }}{{end}}{{end}}{{end}}{{if .VisibleFlags}}
Global Options:
   {{range .VisibleFlags}}{{.}}
   {{end}}{{end}}{{if .Copyright }}
Copyright:
   {{.Copyright}}
   {{end}}{{if .Version}}
Version:
   {{.Version}}
   {{end}}
`, Blue("{{.Name}}"), Yellow("{{.HelpName}}"), Yellow("{{join .Names \", \"}}"))
}
