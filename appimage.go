// Package appimage provides CLI command helpers for AppImage installation, update, and removal.
// It translates CLI context into typed options structs for the appimage package.
package main

import (
	"fmt"
	"path"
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

	// Second positional arg as path/URL when --from is not set
	fromFileAutomatic := context.Args().Get(1)
	if from == "" && fromFileAutomatic != "" {
		from = fromFileAutomatic
	}

	// GitHub: default app name to repo name
	if context.Bool("github") && appName == "" && from != "" {
		fromSplit := strings.Split(strings.Trim(from, "/"), "/")
		appName = fromSplit[len(fromSplit)-1]
	}

	// Direct URL / local file: derive name from basename when not provided
	if !context.Bool("github") && from != "" && appName == "" && executable == "" {
		base := from
		if i := strings.Index(base, "?"); i >= 0 {
			base = base[:i]
		}
		base = path.Base(strings.TrimPrefix(base, "file://"))
		base = strings.TrimSuffix(base, ".AppImage")
		base = strings.TrimSuffix(base, ".appimage")
		if base != "" && base != "." {
			appName = base
		}
	}

	if executable == "" {
		logging.GetLogger().Debugf("Fallback executable name to appName, %s", appName)
		executable = appName
	}
	if appName == "" {
		appName = executable
	}

	executable = strings.TrimSpace(executable)
	appName = strings.TrimSpace(appName)

	if from == "" && appName == "" {
		return types.InstallOptions{}, fmt.Errorf("app name or --from URL is required")
	}
	if from != "" && executable == "" {
		return types.InstallOptions{}, fmt.Errorf("could not determine app name — use: appman install --from <url> --executable <appname>")
	}

	app := types.InstallOptions{
		Name:                   appName,
		From:                   from,
		Executable:             executable,
		FromGithub:             context.Bool("github"),
		RemovePreviousVersions: false,
		UpdateInplace:          context.Bool("update"),
		DoNotFilter:            context.Bool("no-filter"),
		Silent:                 context.Bool("silent"),
		SelectFirst:            context.Bool("select-first"),
		Version:                strings.TrimSpace(context.String("version")),
		SkipIntegrate:          context.Bool("no-integrate"),
	}
	logging.GetLogger().Debug(app)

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
		Silent:     context.Bool("silent"),
		Yes:        context.Bool("yes"),
	}, nil
}
