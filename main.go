package main

import (
	"errors"
	"fmt"
	"os"

	"appman/exceptions"
	"appman/logging"
	"appman/tui"
	"github.com/urfave/cli/v2"
)

var logger = logging.GetLogger()

// https://polyverse.com/blog/how-to-embed-versioning-information-in-go-applications-f76e2579b572/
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
		if errors.Is(err, exceptions.ErrInterrupt) {
			fmt.Println("Aborted!")
			os.Exit(130)
		}

		logger.Fatal(err)
	}
}

func buildApp() *cli.App {
	app := &cli.App{
		Name:    "Appman",
		Usage:   "⚡️ A command line interface to install AppImages",
		Version: getVersion(),
		Authors: []*cli.Author{
			{
				Name:  "Nikolay Yatskov",
				Email: "appman@nikolya.com",
			},
			{
				Name: "Other open source contributors",
			},
		},
		Copyright: "MIT License 2020-2026",
	}
	app.EnableBashCompletion = true
	cli.AppHelpTemplate = tui.AppHelpTemplate()
	app.Commands = buildCommands()

	return app
}

func buildCommands() []*cli.Command {
	return []*cli.Command{
		buildInstallCommand(),
		buildUpdateCommand(),
		buildSelfUpdateCommand(),
		buildSearchCommand(),
		buildUpgradeCommand(),
		buildRemoveCommand(),
		buildListCommand(),
		buildInitCommand(),
		buildDaemonCommand(),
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
			&cli.BoolFlag{Name: "index"},
		},
	}
}

func buildInitCommand() *cli.Command {
	return &cli.Command{
		Name:   "init",
		Usage:  "Configure appman interactively",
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
