// Package appimage provides CLI command helpers for AppImage installation, update, and removal.
// It translates CLI context into typed options structs for the appimage package.
package main

import (
	"fmt"
	"strings"

	"appman/exceptions"
	"appman/logging"
	"appman/tui"
	"appman/types"
	"github.com/urfave/cli/v2"
)

func installAppImageOptionsFromCLIContext(context *cli.Context) (types.InstallOptions, error) {
	executable := context.String("executable")
	appName := context.Args().First()

	from := context.String("from")
	if context.Bool("github") && from == "" {
		fmt.Printf("Installing from github requires the %s flag.\n", tui.Yellow("--from"))
		return types.InstallOptions{}, exceptions.ErrGitHubFromFlagMissing
	}

	// use the repo name as appName
	if context.Bool("github") && appName == "" {
		fromSplit := strings.Split(from, "/")
		appName = fromSplit[len(fromSplit)-1]
	}

	if context.String("executable") == "" {
		logging.Logger.Debugf("Fallback executable name to appName, %s", context.Args().First())

		executable = appName
	}

	// get the second argument if provided, and if --from is not passed, to make the command line
	// interface more intuitive (originally suggested by @eadmaster at https://appman/issues/31)
	fromFileAutomatic := context.Args().Get(1)
	if from == "" && fromFileAutomatic != "" {
		from = fromFileAutomatic
	}

	app := types.InstallOptions{
		Name:                   appName,
		From:                   from,
		Executable:             strings.Trim(executable, " "),
		FromGithub:             context.Bool("github"),
		RemovePreviousVersions: false,
		UpdateInplace:          context.Bool("update"),
		DoNotFilter:            context.Bool("no-filter"),
		Silent:                 context.Bool("silent"),
		SelectFirst:            context.Bool("select-first"),
	}
	logging.Logger.Debug(app)

	return app, nil
}

func updateAppImageOptionsFromCLIContext(context *cli.Context) (types.Options, error) {
	executable := context.String("executable")
	if context.String("executable") == "" {
		executable = context.Args().First()
	}

	return types.Options{
		Name:              context.Args().First(),
		From:              context.String("from"),
		Executable:        executable,
		UseAppImageUpdate: context.Bool("with-au"),
		NoAppImageUpdate:  context.Bool("no-au"),
		ForceRemove:       context.Bool("force-remove"),
		Force:             context.Bool("force"),
		Silent:            context.Bool("silent"),
		AllowPrerelease:   context.Bool("pre"),
		DoNotFilter:       context.Bool("no-filter"),
	}, nil
}

func removeAppImageOptionsFromCLIContext(context *cli.Context) (types.RemoveOptions, error) {
	executable := context.String("executable")
	if context.String("executable") == "" {
		executable = context.Args().First()
	}

	return types.RemoveOptions{
		Executable: executable,
	}, nil
}
