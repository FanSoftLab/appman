// Package tui provides terminal UI utilities for the appman application.
// It includes colorized output functions (Yellow, Green, Blue, Red) for consistent
// visual feedback across the CLI, custom help templates for the urfave/cli framework,
// and a file download function with progress bar display.
package tui

import (
	"fmt"
	"strings"
)

// AppHelpTemplate returns the main application help page shown by
// `appman --help` / `appman help`. It stays short: details live in
// `appman <command> --help`.
func AppHelpTemplate() string {
	cmd := func(name, desc string) string {
		return "  " + PadRight(Bold(name), 16) + desc + "\n"
	}
	ex := func(c, note string) string {
		return "  " + PadRight(Cyan(c), 44) + Dim(note) + "\n"
	}

	var b strings.Builder
	b.WriteString("\n" + Cyan("◆") + " " + Bold("appman") + "  " + Dim("Package manager for AppImages on Linux") + "\n\n")
	b.WriteString(Dim("Usage:") + " appman <command> [options] [arguments]\n")

	b.WriteString("\n" + Header("Apps") + "\n")
	b.WriteString(cmd("install, i", "Install from the catalog, GitHub Releases, a URL or a file"))
	b.WriteString(cmd("update, u", "Update one app"))
	b.WriteString(cmd("upgrade", "Update all installed apps"))
	b.WriteString(cmd("remove", "Uninstall an app and its desktop files"))
	b.WriteString(cmd("list", "Show installed apps"))
	b.WriteString(cmd("info", "Show details for one app"))
	b.WriteString(cmd("history, hist", "Show install and update history"))

	b.WriteString("\n" + Header("Discover") + "\n")
	b.WriteString(cmd("search", "Search the catalogs (interactive without arguments)"))
	b.WriteString(cmd("catalog", "Manage catalogs: official, personal, remote"))

	b.WriteString("\n" + Header("Maintenance") + "\n")
	b.WriteString(cmd("export", "Save the list of installed apps to JSON"))
	b.WriteString(cmd("import", "Install apps from an export file"))
	b.WriteString(cmd("repair", "Fix source metadata so updates work"))
	b.WriteString(cmd("config, cfg", "Show or change settings"))
	b.WriteString(cmd("daemon, d", "Check for updates in the background"))
	b.WriteString(cmd("version, v", "Show the appman version"))

	b.WriteString("\n" + Header("Examples") + "\n")
	b.WriteString(ex("appman search", "browse and install"))
	b.WriteString(ex("appman install <appname>", "from the catalog"))
	b.WriteString(ex("appman install --github --from owner/repo", "from GitHub Releases"))
	b.WriteString(ex("appman install --from <url-or-file>", "from a URL or a local file"))
	b.WriteString(ex("appman upgrade", "update everything"))

	b.WriteString("\n" + Dim("Options:") + " -h, --help   -v, --version\n")
	b.WriteString(Dim("More:") + "    appman <command> --help\n\n")
	return b.String()
}

// CommandHelpTemplate returns help for a single subcommand (`appman <cmd> --help`).
func CommandHelpTemplate() string {
	return fmt.Sprintf(`
%s  {{.HelpName}} — {{.Usage}}

%s
   {{if .UsageText}}{{.UsageText}}{{else}}{{.HelpName}}{{if .VisibleFlags}} [options]{{end}} {{if .ArgsUsage}}{{.ArgsUsage}}{{else}}[arguments...]{{end}}{{end}}

{{if .Description}}%s
{{.Description}}
{{end}}{{if .VisibleFlags}}
%s
   {{range .VisibleFlags}}{{.}}
   {{end}}{{end}}{{if .VisibleCommands}}
%s
{{range .VisibleCommands}}   %s{{ "\t"}}{{.Usage}}
{{end}}{{end}}
%s  Run %s for the full overview, or %s for another command.
`,
		Cyan("◆"),
		Header("Usage"),
		Header("Description"),
		Header("Options"),
		Header("Subcommands"),
		Bold("{{join .Names \", \"}}"),
		Dim("ℹ"),
		Cyan("appman --help"),
		Cyan("appman <command> --help"),
	)
}
