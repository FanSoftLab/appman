package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"appman/exceptions"
	"appman/logging"
	"appman/tui"
	"github.com/urfave/cli/v2"
)

var (
	BuildVersion = "(local dev build)"
	BuildTime    string
	BuildSource  string
)

// DefaultUpdateURLPrefix is the base URL for checking appman self-updates.
const DefaultUpdateURLPrefix = "https://github.com/nikolya/appman/releases/download/continuous"

func getVersion() string {
	return fmt.Sprintf("Build:%s %s", BuildVersion, BuildTime)
}

func main() {
	app := buildApp()

	err := app.Run(os.Args)
	if err != nil {
		handleCLIError(app, err)
	}
}

func buildApp() *cli.App {
	app := &cli.App{
		Name:  "appman",
		Usage: "Delightful package manager for AppImages",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "version",
				Aliases: []string{"v"},
				Usage:   "Show version information",
				Action: func(*cli.Context, bool) error {
					fmt.Printf("appman %s\n", getVersion())
					if BuildSource != "" {
						fmt.Printf("source: %s\n", BuildSource)
					}
					os.Exit(0)
					return nil
				},
			},
		},
	}
	app.EnableBashCompletion = true
	cli.AppHelpTemplate = tui.AppHelpTemplate()
	cli.CommandHelpTemplate = tui.CommandHelpTemplate()
	cli.SubcommandHelpTemplate = tui.CommandHelpTemplate()
	app.Commands = buildCommands()

	return app
}


// handleCLIError prints a user-facing message and exits.
// Cancellations (Ctrl+C, fuzzy-finder abort) are not treated as failures.
func handleCLIError(app *cli.App, err error) {
	logger := logging.GetLogger()
	errMsg := err.Error()

	// User cancelled (Esc / Ctrl+C in interactive UI) — exit quietly, no leftover text
	if errors.Is(err, exceptions.ErrInterrupt) ||
		errors.Is(err, exceptions.ErrUserAborted) ||
		isUserAbort(errMsg) {
		logger.Debugf("User cancelled: %v", err)
		os.Exit(0)
	}

	if strings.Contains(errMsg, "flag provided but not defined") {
		flagName := extractFlagName(errMsg)
		if flagName != "" {
			if suggestedCmd := findCommandWithFlag(app.Commands, flagName); suggestedCmd != "" {
				fmt.Fprintf(os.Stderr, "%s  Flag %q is not a global flag.\n   Use it with the %q command:\n     appman %s --%s ...\n",
					tui.Red("✗"),
					flagName,
					suggestedCmd,
					suggestedCmd,
					flagName)
				logger.Errorf("Command failed: %v", err)
				os.Exit(1)
			}
		}
	}

	fmt.Fprintf(os.Stderr, "%s  %s\n", tui.Red("✗"), errMsg)
	if strings.Contains(errMsg, "no candidate") || strings.Contains(errMsg, "not found in enabled catalogs") {
		logger.Warnf("Command failed: %v", err)
	} else {
		logger.Errorf("Command failed: %v", err)
	}
	os.Exit(1)
}

func isUserAbort(errMsg string) bool {
	lower := strings.ToLower(errMsg)
	return strings.Contains(lower, "abort") ||
		strings.Contains(lower, "canceled") ||
		strings.Contains(lower, "cancelled") ||
		strings.Contains(lower, "interrupt")
}

func extractFlagName(errMsg string) string {
	// Error format: "flag provided but not defined: -github"
	// or "flag provided but not defined: --github"
	parts := strings.Split(errMsg, ":")
	if len(parts) < 2 {
		return ""
	}
	flag := strings.TrimSpace(parts[len(parts)-1])
	flag = strings.TrimPrefix(flag, "-")
	flag = strings.TrimPrefix(flag, "-")
	if flag == "" {
		return ""
	}
	return flag
}

func findCommandWithFlag(commands []*cli.Command, flagName string) string {
	for _, cmd := range commands {
		for _, f := range cmd.Flags {
			for _, name := range f.Names() {
				if name == flagName {
					return cmd.Name
				}
			}
		}
		// Check subcommands recursively
		if len(cmd.Subcommands) > 0 {
			if found := findCommandWithFlag(cmd.Subcommands, flagName); found != "" {
				return found
			}
		}
	}
	return ""
}

func buildCommands() []*cli.Command {
	return []*cli.Command{
		buildVersionCommand(),
		buildInstallCommand(),
		buildUpdateCommand(),
		// buildSelfUpdateCommand(), // temporarily disabled — see buildSelfUpdateCommand()
		buildSearchCommand(),
		buildUpgradeCommand(),
		buildRemoveCommand(),
		buildListCommand(),
		buildExportCommand(),
		buildImportCommand(),
		buildInfoCommand(),
		buildHistoryCommand(),
		buildRepairCommand(),
		buildCatalogCommand(),
		buildConfigCommand(),
		buildDaemonCommand(),
	}
}

func buildVersionCommand() *cli.Command {
	return &cli.Command{
		Name:    "version",
		Aliases: []string{"v"},
		Usage:   "Show version information",
		Action: func(*cli.Context) error {
			fmt.Printf("appman %s\n", getVersion())
			if BuildSource != "" {
				fmt.Printf("source: %s\n", BuildSource)
			}
			return nil
		},
	}
}

func buildInstallCommand() *cli.Command {
	return &cli.Command{
		Name:    "install",
		Usage:   "Install an AppImage from the catalog, GitHub, or a URL",
		Aliases: []string{"i"},
		Action:  installAppImageCliContextWrapper,
		ArgsUsage: "[app-name]",
		Description: `Install an AppImage onto your system.

The installer downloads the file, extracts an icon, optionally creates a
.desktop entry, and places a symlink in ~/.local/bin so you can run the app
by name.

SOURCES
   Catalog (default)
      Look up the app by name in the AppImage catalog.
         appman install <appname>

   GitHub Releases
      Fetch AppImage assets from a GitHub repository.
         appman install --github --from <owner>/<repo> <appname>

      <owner>/<repo>  — repository that publishes .AppImage assets
      <appname>         — local binary name (optional; defaults to the repo name)

      Examples:
         appman install --github --from <owner>/<repo> <appname>
         appman install --github --from <owner>/<repo> <appname> --select-first --silent
         appman install --github --from <owner>/<repo> --executable <appname>

   Direct URL, local path, or file:// URI
         appman install --from <url>
         appman install --from <url> --executable <appname>
         appman install --from <path-to.AppImage>
         appman install --from <path-to.AppImage> --executable <appname>
         appman install --from file:///path/to/App.AppImage --executable <appname>

      • http(s) URL — download AppImage
      • local path — relative or absolute (converted to file:// automatically)
      • file:///… — explicit URI form
      • without --executable / <appname>, the name is derived from the file basename

OPTIONS (common)
   --github              Use --from as GitHub owner/repo
   --from VALUE          GitHub slug, https URL, local path, or file:// URI
   --executable NAME     Binary name in ~/.local/bin (default: app name)
   --select-first        Auto-pick latest release / first matching asset
   --silent, -q          No interactive questions (scripts/CI)
   --no-filter           Offer AppImages for all architectures
   --update, -u          Allow reinstall if the app is already installed

WHAT GETS CREATED
   • AppImage file under localstore (see: appman config)
   • Symlink: ~/.local/bin/<executable>
   • Icon + .desktop entry (if integrate=yes, or you answer yes when asked)`,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "executable", Usage: "Binary name in ~/.local/bin (default: app name)"},
			&cli.StringFlag{Name: "from", Usage: "GitHub owner/repo (with --github), https URL, local path, or file:// URI"},
			&cli.BoolFlag{Name: "github", Usage: "Treat --from as a GitHub owner/repo slug"},
			&cli.BoolFlag{Name: "select-first", Usage: "Auto-select the first release and matching AppImage asset"},
			&cli.BoolFlag{Name: "update", Aliases: []string{"u"}, Usage: "Allow reinstall if already installed"},
			&cli.BoolFlag{Name: "silent", Aliases: []string{"q", "no-interactive"}, Usage: "Non-interactive mode (no prompts)"},
			&cli.BoolFlag{Name: "no-filter", Usage: "Show AppImages for all architectures, not only the current CPU"},
		},
	}
}

func buildUpdateCommand() *cli.Command {
	return &cli.Command{
		Name:      "update",
		Usage:     "Update a specific installed AppImage",
		Action:    updateAppImageCliContextWrapper,
		Aliases:   []string{"u"},
		ArgsUsage: "<app-name>",
		Description: `Update one installed AppImage.

The app name is required. To update every installed app, use:
   appman upgrade

Update strategy:
   1. AppImageUpdate / zsync when the file embeds .upd_info (skip with --no-au)
   2. Source channel from the install profile (GitHub / catalog)
   3. Version compare uses semver when possible, otherwise release dates

EXAMPLES:
   appman update <appname>
   appman update <appname> --silent
   appman update <appname> --force
   appman update <appname> --pre
   appman update <appname> --no-au`,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "executable", Usage: "Executable name used as the unique identifier"},
			&cli.BoolFlag{Name: "select-first", Usage: "Auto-select the first release/asset when multiple exist"},
			&cli.BoolFlag{Name: "with-au", Aliases: []string{"with-appimageupdate", "appimageupdate", "au"}, Usage: "Force AppImageUpdate (zsync) when .upd_info exists"},
			&cli.BoolFlag{Name: "no-au", Usage: "Skip AppImageUpdate/zsync; use source (GitHub/catalog) only"},
			&cli.BoolFlag{Name: "force", Usage: "Reinstall even if the version tag looks the same"},
			&cli.BoolFlag{Name: "pre", Usage: "Allow GitHub prerelease versions"},
			&cli.BoolFlag{Name: "force-remove", Usage: "Remove the old package before installing the new one"},
			&cli.BoolFlag{Name: "silent", Aliases: []string{"q", "no-interactive"}, Usage: "Non-interactive mode with less output"},
			&cli.BoolFlag{Name: "no-filter", Usage: "Show AppImages for all architectures"},
		},
	}
}

// self-update is temporarily disabled — automatic appman upgrades are not
// supported for the time being. Re-enable when a stable release channel exists.
func buildSelfUpdateCommand() *cli.Command {
	return &cli.Command{
		Name:  "self-update",
		Usage: "Check for updates and update appman (currently disabled)",
		// Action: selfUpdateCliContextWrapper,
		Action: func(*cli.Context) error {
			fmt.Println("self-update is temporarily disabled.")
			fmt.Println("Install a newer build manually from the project releases when available.")
			return nil
		},
		Hidden: true, // hide from help until re-enabled
		// Hidden: BuildSource != "github",
	}
}

func buildSearchCommand() *cli.Command {
	return &cli.Command{
		Name:      "search",
		Usage:     "Search the AppImage catalog",
		Action:    searchAppImagesCliContextWrapper,
		ArgsUsage: "[query]",
		Description: `Search the AppImage catalog for available applications.

MODES
   appman search                   Interactive finder (list + preview)
   appman search <query>           Non-interactive search
   appman search -c Office         Only apps in category Office
   appman search -c Network vlc    Query within a category
   appman search --list-categories List all catalog categories

CATEGORY FILTER
   --category / -c accepts one or more categories (comma-separated).
   Matching is case-insensitive. Multiple values mean OR
   (e.g. -c "Network,Utility").

EXAMPLES:
   appman search
   appman search Obsidian
   appman search -c Office
   appman search -c Office notes
   appman search --list-categories`,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "name", Aliases: []string{"n"}, Usage: "Search query (same as positional argument)"},
			&cli.StringFlag{Name: "category", Aliases: []string{"c"}, Usage: "Filter by category (comma-separated, OR)"},
			&cli.BoolFlag{Name: "list-categories", Usage: "List all categories in the catalog and exit"},
		},
	}
}

func buildUpgradeCommand() *cli.Command {
	return &cli.Command{
		Name:   "upgrade",
		Usage:  "Update all installed AppImages",
		Action: upgradeAppImageCliContextWrapper,
		Description: `Check every installed AppImage for updates and apply them (non-interactive).

Unlike "appman update <name>", this command updates every app.

Use --dry-run / --check to only report which apps have updates (no download).

EXAMPLES:
   appman upgrade
   appman upgrade --dry-run
   appman upgrade --check`,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "dry-run", Aliases: []string{"check", "n"}, Usage: "Only check for updates; do not download or install"},
		},
	}
}

func buildRemoveCommand() *cli.Command {
	return &cli.Command{
		Name:   "remove",
		Usage:  "Remove an installed AppImage",
		Action: removeAppImageCliContextWrapper,
		Description: `Uninstall an AppImage and clean up its integration files.

Removes the AppImage binary, icon, .desktop entry, index metadata,
and the symlink in ~/.local/bin.

EXAMPLES:
   appman remove <appname>
   appman remove <appname> --yes
   appman remove <appname> --silent`,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "yes", Aliases: []string{"y"}, Usage: "Skip confirmation prompts"},
			&cli.BoolFlag{Name: "silent", Aliases: []string{"q", "no-interactive"}, Usage: "Non-interactive mode with less output"},
		},
	}
}

func buildListCommand() *cli.Command {
	return &cli.Command{
		Name:   "list",
		Usage:  "List installed AppImages",
		Action: listAppImageCliContextWrapper,
		Description: `Show all AppImages managed by appman, sorted by name.

Columns: NAME, VERSION, SIZE, UPDATED

EXAMPLES:
   appman list
   appman list --no-color`,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "no-color", Usage: "Plain text output without colors"},
		},
	}
}


func buildExportCommand() *cli.Command {
	return &cli.Command{
		Name:      "export",
		Usage:     "Export the list of installed AppImages to a JSON file",
		Action:    exportAppImageCliContextWrapper,
		ArgsUsage: "[file]",
		Description: `Export all installed AppImages to a portable JSON manifest.

The file records each app name, version, and source (catalog / GitHub / URL)
so it can be re-imported on another machine with "appman import".

OUTPUT
   appman export                 Write JSON to stdout
   appman export apps.json       Write to apps.json
   appman export -o apps.json    Same via --output

EXAMPLES:
   appman export > my-apps.json
   appman export ~/appman-apps.json
   appman export -o backup.json`,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "output", Aliases: []string{"o"}, Usage: "Output file path (default: stdout)"},
		},
	}
}

func buildImportCommand() *cli.Command {
	return &cli.Command{
		Name:      "import",
		Usage:     "Install AppImages from an export JSON file",
		Action:    importAppImageCliContextWrapper,
		ArgsUsage: "<file>",
		Description: `Install apps listed in a JSON file produced by "appman export".

VERSION MODE
   default          Prefer versions recorded in the export file when possible
   --latest, -l     Always install the newest available release
                    (even if the export lists an older version)

BEHAVIOUR
   Already installed apps are skipped unless --reinstall is set.
   Use --yes to skip the confirmation prompt (automation / scripts).
   Use --silent for non-interactive install prompts where supported.

EXAMPLES:
   appman import apps.json
   appman import apps.json --latest
   appman import apps.json --latest --yes
   appman import apps.json --reinstall`,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "latest", Aliases: []string{"l"}, Usage: "Install latest versions instead of pinned ones from the file"},
			&cli.BoolFlag{Name: "yes", Aliases: []string{"y"}, Usage: "Skip confirmation prompt"},
			&cli.BoolFlag{Name: "reinstall", Usage: "Reinstall even if the app is already present"},
			&cli.BoolFlag{Name: "silent", Aliases: []string{"q"}, Usage: "Reduce interactive prompts during install"},
		},
	}
}

func buildInfoCommand() *cli.Command {
	return &cli.Command{
		Name:   "info",
		Usage:  "Show detailed information about an installed AppImage",
		Action: infoAppImageCliContextWrapper,
		Description: `Display full metadata for an installed AppImage.

Shows version, size, install/update dates, file paths, source
(catalog / GitHub / URL), and update history when available.

EXAMPLES:
   appman info <appname>
   appman info <appname>`,
	}
}

func buildHistoryCommand() *cli.Command {
	return &cli.Command{
		Name:    "history",
		Usage:   "Show install/update history (all apps or one app)",
		Aliases: []string{"hist"},
		Action:  historyAppImageCliContextWrapper,
		Description: `Show version history for installed AppImages, newest first.

Without arguments, lists events for every installed app.
With an app name, shows only that app's history.

History is stored in each app's index file and is deleted when the app is removed.

EXAMPLES:
   appman history
   appman history <appname>
   appman hist <appname>`,
	}
}

func buildRepairCommand() *cli.Command {
	return &cli.Command{
		Name:   "repair",
		Usage:  "Fix install metadata so automatic updates work",
		Action: repairAppImageCliContextWrapper,
		Description: `Repair source metadata for installed AppImages.

Fixes common problems that break automatic updates:
  • Direct-URL installs that are actually GitHub release assets
  • Missing asset name / architecture pattern
  • Empty or wrong source type (catalog vs GitHub)

Without arguments, repairs every installed app.
With an app name, repairs only that app.
With --github --from owner/repo, forces the GitHub source for that app.

EXAMPLES:
   appman repair
   appman repair <appname>
   appman repair <appname> --github --from <owner>/<repo>`,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "github", Usage: "Set source to GitHub (requires --from owner/repo)"},
			&cli.StringFlag{Name: "from", Usage: "GitHub owner/repo slug or catalog name to store as source"},
		},
	}
}

func buildConfigCommand() *cli.Command {
	return &cli.Command{
		Name:    "config",
		Usage:   "Show or change appman configuration",
		Action:  configCliContextWrapper,
		Aliases: []string{"cfg"},
		Description: `View and edit appman settings stored in ~/.config/appman/config.json.

CONFIGURATION KEYS:
   mirror             Catalog mirror URL template (must contain %s for the app name)
   mirrorroot         Base URL of the AppImage catalog
   localstore         Directory where AppImage files are stored
   iconstore          Directory for extracted icons
   indexstore         Directory for per-app JSON index files
   applicationstore   Directory for .desktop entries
   customicontheme    Use a custom icon theme (true / false)
   integrate          Desktop integration: yes | no | ask
   appimagesuffix     Suffix shown next to the app name in menus

INTEGRATE VALUES:
   yes   Always create desktop entries and symlinks
   no    Never integrate
   ask   Prompt on each install (default)

EXAMPLES:
   appman config
   appman config --show
   appman config --set localstore=/opt/appimages
   appman config --set integrate=yes
   appman config --set customicontheme=true
   appman config --reset

NOTES:
   - Changes take effect immediately
   - Path values support tilde (~) expansion`,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "show", Usage: "Show current configuration (default action)", Aliases: []string{"s"}},
			&cli.StringFlag{Name: "set", Usage: "Set a value (format: key=value)", Aliases: []string{"S"}},
			&cli.BoolFlag{Name: "reset", Usage: "Reset all settings to defaults", Aliases: []string{"r"}},
		},
	}
}


func buildCatalogCommand() *cli.Command {
	return &cli.Command{
		Name:  "catalog",
		Usage: "Manage application catalogs (official, personal, remote)",
		Description: `Catalogs are used for "appman search" and "appman install <name>".

TYPES
  official   Public AppImage index (MirrorRoot in config). Can be disabled.
  personal   Your local catalog (one file). GitHub apps only. No upload/PR.
  remote     Extra catalogs from GitHub / HTTPS URL / local JSON (any number).
             Order in "catalog list" = search/install priority among remotes
             (after personal, before official).

PRIORITY (install / search by name)
  1. personal
  2. remotes (top of list first)
  3. official (if enabled)

ENABLE / DISABLE
  appman catalog enable official|personal|<remote-id>
  appman catalog disable official|personal|<remote-id>

REMOTE
  appman catalog add <url|github-repo|path> [--name ID]
  appman catalog remove <remote-id>
  appman catalog update [remote-id]
  appman catalog edit <remote-id> [--name NAME] [--origin URL]
  appman catalog move <remote-id> up|down
  appman catalog priority <remote-id> <n>   # 1 = highest among remotes

APPS IN LOCAL CATALOG (GitHub only; install not required if --slug is set)
  appman catalog apps list [personal|remote-id]
  appman catalog apps add [--slug owner/repo] [-e name]
  appman catalog apps add personal --slug owner/repo -e myname
  appman catalog apps remove <appname> [personal|remote-id]
  appman catalog apps edit <appname> [--slug owner/repo] [-e name]

PERSONAL (same catalog; shortcuts)
  appman catalog personal show
  appman catalog personal refresh
  appman catalog personal add --slug owner/repo [-e name]
  appman catalog personal add <installed-github-app>
  appman catalog personal remove <appname>
  appman catalog personal edit --summary "..." --categories "Office,Utility"
  appman catalog personal edit --slug owner/repo --homepage https://...
  appman catalog personal clear [--yes]
  appman catalog personal export [file]

IMPORT
  appman catalog import <url|path>              # as remote
  appman catalog import <url|path> --as-personal [--force]

When ALL catalogs are disabled, search and install-by-name explain how to re-enable.
Install with --github / --from still works without catalogs.`,
		Subcommands: []*cli.Command{
			{Name: "list", Aliases: []string{"ls", "status"}, Usage: "List catalogs, status, and remote priority order", Action: catalogListCli},
			{Name: "enable", Usage: "Enable official, personal, or a remote catalog", ArgsUsage: "<official|personal|remote-id>", Action: catalogEnableCli},
			{Name: "disable", Usage: "Disable official, personal, or a remote catalog", ArgsUsage: "<official|personal|remote-id>", Action: catalogDisableCli},
			{
				Name: "add", Usage: "Add a remote catalog (URL, GitHub repo, or local JSON)", ArgsUsage: "<url|path>",
				Flags: []cli.Flag{&cli.StringFlag{Name: "name", Usage: "Local id/name"}},
				Action: catalogAddCli,
			},
			{Name: "remove", Aliases: []string{"rm"}, Usage: "Remove a remote catalog", ArgsUsage: "<remote-id>", Action: catalogRemoveRemoteCli},
			{Name: "update", Usage: "Refresh remote catalog cache from origin", ArgsUsage: "[remote-id]", Action: catalogUpdateCli},
			{
				Name: "edit", Usage: "Edit a remote catalog name or origin URL", ArgsUsage: "<remote-id>",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "name", Usage: "Display name"},
					&cli.StringFlag{Name: "origin", Usage: "New origin URL / path (re-fetches)"},
				},
				Action: catalogEditRemoteCli,
			},
			{
				Name: "move", Usage: "Change remote priority (up = higher, earlier in list)", ArgsUsage: "<remote-id> <up|down>",
				Action: catalogMoveCli,
			},
			{
				Name: "priority", Usage: "Set remote priority position (1 = highest among remotes)", ArgsUsage: "<remote-id> <n>",
				Action: catalogPriorityCli,
			},
			{
				Name: "import", Usage: "Import catalog JSON as remote or into personal", ArgsUsage: "<url|path>",
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "as-personal", Usage: "Merge into personal catalog"},
					&cli.BoolFlag{Name: "force", Usage: "Overwrite existing personal entries"},
					&cli.StringFlag{Name: "name", Usage: "Name when adding as remote"},
				},
				Action: catalogImportCli,
			},
			{
				Name:  "apps",
				Usage: "Add/remove/edit apps in personal or local-file catalogs",
				Description: `Manage application entries in a local catalog.

Target catalog:
  personal     default local catalog
  <remote-id>  only if that remote was added from a local path / file://

Examples:
  appman catalog apps list
  appman catalog apps list personal
  appman catalog apps add --slug usebruno/bruno
  appman catalog apps add personal --slug owner/repo -e myname
  appman catalog apps remove bruno
  appman catalog apps edit bruno --slug owner/repo`,
				Subcommands: []*cli.Command{
					{
						Name: "list", Aliases: []string{"ls", "show"}, Usage: "List apps in a local catalog",
						ArgsUsage: "[personal|remote-id]", Action: catalogAppsListCli,
					},
					{
						Name: "add", Usage: "Add GitHub app entry", ArgsUsage: "[personal|remote-id]",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "slug", Required: true, Usage: "GitHub owner/repo"},
							&cli.StringFlag{Name: "executable", Aliases: []string{"e"}, Usage: "Local name (default: repo name)"},
						},
						Action: catalogAppsAddCli,
					},
					{
						Name: "remove", Aliases: []string{"rm"}, Usage: "Remove app entry",
						ArgsUsage: "<appname> [personal|remote-id]", Action: catalogAppsRemoveCli,
					},
					{
						Name: "edit", Usage: "Edit app entry (summary, categories, slug, …)", ArgsUsage: "<appname> [personal|remote-id]",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "slug", Usage: "GitHub owner/repo"},
							&cli.StringFlag{Name: "executable", Aliases: []string{"e"}, Usage: "Rename"},
							&cli.StringFlag{Name: "name", Usage: "Display name"},
							&cli.StringFlag{Name: "summary", Aliases: []string{"description", "desc"}, Usage: "Short description"},
							&cli.StringFlag{Name: "categories", Aliases: []string{"c"}, Usage: "Comma-separated categories"},
							&cli.StringFlag{Name: "homepage", Usage: "Project homepage URL"},
							&cli.StringFlag{Name: "maintainer", Usage: "Maintainer"},
							&cli.StringFlag{Name: "notes", Usage: "Free-form notes"},
							&cli.StringFlag{Name: "version", Usage: "Version tag"},
							&cli.StringFlag{Name: "url", Usage: "Direct download URL"},
						},
						Action: catalogAppsEditCli,
					},
				},
			},
			{
				Name:  "personal",
				Usage: "Manage your personal catalog (GitHub apps only)",
				Subcommands: []*cli.Command{
					{Name: "show", Aliases: []string{"list", "ls"}, Usage: "Show personal catalog apps",
						Flags: []cli.Flag{
							&cli.BoolFlag{Name: "verbose", Aliases: []string{"v"}, Usage: "Show description and categories under each app"},
						},
						Action: catalogPersonalShowCli},
					{Name: "refresh", Usage: "Re-fetch summary/categories/version from GitHub for all personal apps", Action: catalogPersonalRefreshCli},
					{Name: "add", Usage: "Add app (installed name or --slug owner/repo)", ArgsUsage: "[appname]",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "slug", Usage: "GitHub owner/repo (required if app not installed from GitHub)"},
							&cli.StringFlag{Name: "executable", Aliases: []string{"e"}, Usage: "Local name (default: repo name)"},
						},
						Action: catalogPersonalAddCli},
					{Name: "remove", Aliases: []string{"rm"}, Usage: "Remove app", ArgsUsage: "<appname>", Action: catalogPersonalRemoveCli},
					{
						Name: "edit", Usage: "Edit entry (summary, categories, slug, homepage, …)", ArgsUsage: "<appname>",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "slug", Usage: "GitHub owner/repo"},
							&cli.StringFlag{Name: "executable", Aliases: []string{"e"}, Usage: "Rename executable/id"},
							&cli.StringFlag{Name: "name", Usage: "Display name"},
							&cli.StringFlag{Name: "summary", Aliases: []string{"description", "desc"}, Usage: "Short description"},
							&cli.StringFlag{Name: "categories", Aliases: []string{"c"}, Usage: "Comma-separated categories (e.g. Office,Utility)"},
							&cli.StringFlag{Name: "homepage", Usage: "Project homepage URL"},
							&cli.StringFlag{Name: "maintainer", Usage: "Maintainer name or contact"},
							&cli.StringFlag{Name: "notes", Usage: "Free-form notes"},
							&cli.StringFlag{Name: "version", Usage: "Pinned / preferred version tag"},
							&cli.StringFlag{Name: "url", Usage: "Direct download URL (sets source to url)"},
						},
						Action: catalogPersonalEditCli,
					},
					{
						Name: "clear", Usage: "Remove all apps", Action: catalogPersonalClearCli,
						Flags: []cli.Flag{&cli.BoolFlag{Name: "yes", Aliases: []string{"y"}, Usage: "Skip confirmation"}},
					},
					{Name: "export", Usage: "Write personal catalog JSON", ArgsUsage: "[file]", Action: catalogPersonalExportCli},
				},
			},
		},
	}
}

func buildDaemonCommand() *cli.Command {
	return &cli.Command{
		Name:    "daemon",
		Usage:   "Run or install a background update checker",
		Action:  daemonCliContextWrapper,
		Aliases: []string{"d"},
		Description: `Periodically check installed AppImages for updates.

Without flags, runs the checker in the foreground.
With --install, installs a systemd user service so checks run automatically.

EXAMPLES:
   appman daemon
   appman daemon --install`,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "install", Usage: "Install a systemd user unit for automatic update checks"},
		},
	}
}
