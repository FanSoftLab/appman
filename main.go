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
		logger := logging.GetLogger()
		
		if errors.Is(err, exceptions.ErrInterrupt) {
			fmt.Println("Aborted!")
			os.Exit(130)
		}

		errMsg := err.Error()

		// Show user-friendly message to stderr
		if strings.Contains(errMsg, "flag provided but not defined") {
			flagName := extractFlagName(errMsg)
			if flagName != "" {
				if suggestedCmd := findCommandWithFlag(app.Commands, flagName); suggestedCmd != "" {
					fmt.Fprintf(os.Stderr, "%s  flag %q is not a global flag.\n   Did you mean to use it with the %q command?\n\n   Example:\n     appman %s --%s ...\n",
						tui.Red("✗ Error"),
						flagName,
						suggestedCmd,
						suggestedCmd,
						flagName)
					os.Exit(1)
				}
			}
		}

		// For other errors, show a clean message
		fmt.Fprintf(os.Stderr, "%s  %s\n", tui.Red("✗ Error"), errMsg)
		
		// Log to file (not stdout/stderr)
		logger.Errorf("Command failed: %v", err)
		os.Exit(1)
	}
}

func buildApp() *cli.App {
	app := &cli.App{
		Name:      "Appman",
		Usage:     "A command line interface to install AppImages",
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
	app.Commands = buildCommands()

	return app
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
		buildSelfUpdateCommand(),
		buildSearchCommand(),
		buildUpgradeCommand(),
		buildRemoveCommand(),
		buildListCommand(),
		buildConfigCommand(),
		buildInitCommand(),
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
		Usage:   "Installs an AppImage",
		Aliases: []string{"i"},
		Action:  installAppImageCliContextWrapper,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "executable", Usage: "Name of the executable"},
			&cli.StringFlag{Name: "from", Usage: "Provide a repository slug, or a direct URL to an appimage."},
			&cli.BoolFlag{Name: "github", Usage: "Use --from as repository slug to fetch from GitHub"},
			&cli.BoolFlag{Name: "select-first", Usage: "Disable all prompts, and select the first item from the prompt if there are more than one choice."},
			&cli.BoolFlag{Name: "update", Aliases: []string{"u"}, Usage: "Update installed apps while updating metadata."},
			&cli.BoolFlag{Name: "silent", Aliases: []string{"q", "no-interactive"}, Usage: "Do not ask interactive questions, and produce less logging"},
			&cli.BoolFlag{Name: "no-filter", Usage: "Show all appimages regardless of architecture"},
		},
	}
}

func buildUpdateCommand() *cli.Command {
	return &cli.Command{
		Name:    "update",
		Usage:   "Update, downgrade or change a version of an AppImage",
		Action:  updateAppImageCliContextWrapper,
		Aliases: []string{"u", "downgrade", "switch"},
		Description: `Update a specific AppImage or all installed AppImages.

If an app name is provided as an argument, only that AppImage is updated.
If no app name is provided, ALL installed AppImages are checked for updates
(same as the 'upgrade' command).`,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "executable", Usage: "Name of the executable which would be used as the unique identifier of the appimage on your system"},
			&cli.BoolFlag{Name: "select-first", Usage: "Disable all prompts, and select the first item from the prompt if there are more than one choice."},
			&cli.BoolFlag{Name: "with-au", Aliases: []string{"with-appimageupdate", "appimageupdate", "au"}, Usage: "Use AppImageUpdate to delta update your appimage using zsync."},
			&cli.BoolFlag{Name: "force-remove", Usage: "Force a remove of a package before updating it"},
			&cli.BoolFlag{Name: "silent", Aliases: []string{"q", "no-interactive"}, Usage: "Do not ask interactive questions, and produce less logging"},
			&cli.BoolFlag{Name: "no-filter", Usage: "Show all appimages regardless of architecture"},
		},
	}
}

func buildSelfUpdateCommand() *cli.Command {
	return &cli.Command{
		Name:   "self-update",
		Usage:  "Check for updates and update appman",
		Action: selfUpdateCliContextWrapper,
		Hidden: BuildSource != "github",
	}
}

func buildSearchCommand() *cli.Command {
	return &cli.Command{
		Name:   "search",
		Usage:  "Search the appman index",
		Action: searchAppImagesCliContextWrapper,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "name", Aliases: []string{"n"}, Usage: "Search for an app by name directly (skips fuzzy finder)"},
		},
	}
}

func buildUpgradeCommand() *cli.Command {
	return &cli.Command{
		Name:   "upgrade",
		Usage:  "Updates all AppImages",
		Action: upgradeAppImageCliContextWrapper,
	}
}

func buildRemoveCommand() *cli.Command {
	return &cli.Command{
		Name:   "remove",
		Usage:  "Removes an AppImage",
		Action: removeAppImageCliContextWrapper,
	}
}

func buildListCommand() *cli.Command {
	return &cli.Command{
		Name:   "list",
		Usage:  "List the installed AppImages",
		Action: listAppImageCliContextWrapper,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "no-color", Usage: "Do not show AppImage executable names in color"},
		},
	}
}

func buildConfigCommand() *cli.Command {
	return &cli.Command{
		Name:    "config",
		Usage:   "Show or update appman configuration",
		Action:  configCliContextWrapper,
		Aliases: []string{"cfg"},
		Description: `Manage appman configuration settings.

CONFIGURATION KEYS:
   mirror            Mirror URL for AppImage catalog (with %s placeholder)
   mirrorroot        Base mirror URL for AppImage catalog
   localstore        Directory to store downloaded AppImages
   iconstore         Directory to store extracted icons
   indexstore        Directory to store AppImage index files
   applicationstore  Directory for .desktop files
   customicontheme   Use custom icon themes (true/false)
   integrate         Default integration behavior (yes/no/ask)
   appimagesuffix    Suffix appended to AppImage names in menus

INTEGRATE VALUES:
   yes   - Always integrate AppImages (create desktop entries, symlinks)
   no    - Never integrate AppImages
   ask   - Prompt for each AppImage (default)

EXAMPLES:
   # Show current configuration
   appman config
   appman config --show

   # Set a configuration value
   appman config --set localstore=/opt/appimages
   appman config --set integrate=yes
   appman config --set customicontheme=true
   appman config --set appimagesuffix=""

   # Reset configuration to defaults
   appman config --reset

CONFIG FILE LOCATION:
   ~/.config/appman/config.ini

NOTES:
   - Changes take effect immediately
   - Path values support tilde (~) expansion
   - Run 'appman init' for interactive first-time setup`,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "show", Usage: "Show current configuration (default if no flags)", Aliases: []string{"s"}},
			&cli.StringFlag{Name: "set", Usage: "Set a config value (format: key=value)", Aliases: []string{"S"}},
			&cli.BoolFlag{Name: "reset", Usage: "Reset configuration to defaults", Aliases: []string{"r"}},
		},
	}
}

func buildInitCommand() *cli.Command {
	return &cli.Command{
		Name:   "init",
		Usage:  "Configure appman interactively (first-time setup)",
		Action: configCliContextWrapper,
	}
}

func buildDaemonCommand() *cli.Command {
	return &cli.Command{
		Name:    "daemon",
		Usage:   "Runs a daemon which periodically checks for updates for installed appimages",
		Action:  daemonCliContextWrapper,
		Aliases: []string{"d"},
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "install"},
		},
	}
}
