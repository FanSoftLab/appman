// Package tui provides terminal UI utilities for the appman application.
// It includes colorized output functions (Yellow, Green, Blue, Red) for consistent
// visual feedback across the CLI, custom help templates for the urfave/cli framework,
// and a file download function with progress bar display.
package tui

import "fmt"

// AppHelpTemplate returns the main application help page shown by
// `appman --help` / `appman help`.
func AppHelpTemplate() string {
	return fmt.Sprintf(`
%s  %s

%s
   Package manager for AppImages on Linux.
   Install, update, remove and inspect AppImages from the catalog, GitHub Releases, or a direct URL.

%s
   %s <command> [options] [arguments...]

%s
   install, i      Install an AppImage (catalog / GitHub / URL)
   update, u       Update one installed AppImage (name required)
   upgrade         Update all installed AppImages
   remove          Uninstall an AppImage and its integration files
   list            List installed AppImages
   export          Export installed apps to a JSON file
   import          Install apps from an export JSON file
   info            Show detailed metadata for one app
   history, hist   Install/update history (all apps or one app)
   search          Search enabled catalogs (official / personal / remote)
   catalog         Manage catalogs (enable, priority, personal, remote)
   repair          Fix source metadata so automatic updates work
   config, cfg     Show or change configuration
   daemon, d       Background update checker (optional systemd unit)
   version, v      Show appman version
   help, h         Show this help, or help for a command

%s
   --version, -v   Show version information
   --help, -h      Show help

%s
   1) From the AppImage catalog (by name):
        appman install <appname>
        appman install <appname> --silent --select-first

   2) From GitHub Releases (owner/repo):
        appman install --github --from <owner>/<repo> <appname>
        appman install --github --from <owner>/<repo> --executable <appname>
        appman install --github --from <owner>/<repo> <appname> --select-first --silent

      Flags:
        --github              Treat --from as GitHub owner/repo
        --from owner/repo     Repository that publishes AppImage assets
        <appname>               Local name / binary name (optional if derived from repo)
        --executable NAME     Override the binary name in ~/.local/bin
        --select-first        Pick latest release + first matching asset (no prompts)
        --silent, -q          Non-interactive (scripts/CI)
        --no-filter           Show AppImages for all CPU architectures
        --update, -u          Allow reinstall if already installed

   3) From a direct URL, local path, or file:// URI:
        appman install --from <url>
        appman install --from <url> --executable <appname>
        appman install --from <path-to.AppImage>
        appman install --from <path-to.AppImage> --executable <appname>
        appman install --from file:///path/to/App.AppImage --executable <appname>

      Notes:
        • https:// and http:// URLs download the AppImage
        • Relative or absolute local paths are accepted (auto file://)
        • file:///absolute/path.AppImage is supported explicitly
        • If --executable / <appname> is omitted, the name is taken from the file basename

%s
   appman update <appname>         Update one app (name required)
   appman update <appname> --silent
   appman update <appname> --force
   appman upgrade                Update all installed apps

%s
   appman list
   appman export [file]
   appman import <file>
   appman import <file> --latest
   appman info <appname>
   appman history
   appman history <appname>
   appman remove <appname>
   appman search --name <appname>
   appman repair
   appman repair <appname> --github --from <owner>/<repo>
   appman catalog list
   appman catalog personal add <appname>
   appman config
   appman config --set integrate=yes
   appman config --set localstore=~/AppImages

%s
   official     Public AppImage index (MirrorRoot) — enable/disable
   personal     Your local GitHub-app list — add/remove/edit/clear
   remote       Extra JSON catalogs — add/remove/edit/move priority
   Priority:    personal → remotes (list order) → official
   appman catalog list
   appman catalog enable|disable official|personal|<id>
   appman catalog add <url>  |  remove <id>  |  move <id> up|down
   appman catalog apps list
   appman catalog apps add --slug owner/repo [-e name]
   appman catalog apps remove|edit <appname>
   appman catalog personal add --slug owner/repo
   appman catalog personal add <installed-app>

%s
   integrate     yes | no | ask   (default: ask)  desktop shortcuts / icons
   localstore    Directory for AppImage files
   See: appman config --help

%s
   Catalog name:   appman install <appname>
   GitHub:         appman install --github --from <owner>/<repo> <appname>
   Direct URL:     appman install --from <url> [--executable <appname>]
   Local file:     appman install --from <path-to.AppImage> [--executable <appname>]
   file:// URI:    appman install --from file:///path/to/App.AppImage
   Update one:     appman update <appname>
   Update all:     appman upgrade
   Export list:    appman export apps.json
   Catalogs:       appman catalog list
   Import list:    appman import apps.json [--latest]
   Command help:   appman <command> --help
`,
		Blue("appman"), "{{.Usage}}",
		Yellow("ABOUT"),
		Yellow("USAGE"),
		Yellow("appman"),
		Yellow("COMMANDS"),
		Yellow("GLOBAL OPTIONS"),
		Yellow("INSTALL"),
		Yellow("UPDATE"),
		Yellow("MANAGE"),
		Yellow("CATALOGS"),
		Yellow("CONFIGURATION"),
		Yellow("QUICK REFERENCE"),
	)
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
		Blue("appman"),
		Yellow("USAGE"),
		Yellow("DESCRIPTION"),
		Yellow("OPTIONS"),
		Yellow("SUBCOMMANDS"),
		Green("{{join .Names \", \"}}"),
		Blue("ℹ"),
		Yellow("appman --help"),
		Yellow("appman <command> --help"),
	)
}
