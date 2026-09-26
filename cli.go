package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"

	"github.com/AlecAivazis/survey/v2"

	"appman/appimage"
	"appman/config"
	"appman/daemon"
	"appman/exceptions"
	"appman/internal/helpers"
	"appman/search"
	"appman/tui"
	"github.com/urfave/cli/v2"
)

func installAppImageCliContextWrapper(context *cli.Context) error {
	appName := context.Args().First()

	// do not continue if we couldn't find the appname
	if appName == "" && !context.Bool("github") {
		fmt.Printf("%s is not provided\n", tui.Yellow("appname"))
		return nil
	}

	installAppImageOptionsInstance, err := installAppImageOptionsFromCLIContext(context)
	if err != nil && errors.Is(err, exceptions.ErrGitHubFromFlagMissing) {
		return nil
	} else if err != nil {
		return fmt.Errorf("parse install options: %w", err)
	}

	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	err = appimage.Install(context.Context, installAppImageOptionsInstance, *appmanConfig)

	return err
}

func updateAppImageCliContextWrapper(context *cli.Context) error {
	appName := context.Args().First()
	if appName == "" {
		fmt.Printf("%s missing", tui.Green("appname"))
		return nil
	}

	updateAppImageOptionsInstance, err := updateAppImageOptionsFromCLIContext(context)
	if err != nil {
		return fmt.Errorf("parse update options: %w", err)
	}

	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	err = appimage.Update(context.Context, updateAppImageOptionsInstance, *appmanConfig)

	return err
}

func removeAppImageCliContextWrapper(context *cli.Context) error {
	appName := context.Args().First()
	if appName == "" {
		fmt.Printf("%s missing", tui.Green(appName))
		return nil
	}

	removeAppImageOptionsInstance, err := removeAppImageOptionsFromCLIContext(context)
	if err != nil {
		return fmt.Errorf("parse remove options: %w", err)
	}

	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	err = appimage.Remove(removeAppImageOptionsInstance, *appmanConfig)

	return err
}

func listAppImageCliContextWrapper(context *cli.Context) error {
	formatter := "- %s\n"
	if context.Bool("no-color") {
		formatter = "%s\n"
	}

	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	apps, err := appimage.List(*appmanConfig, context.Bool("index"))
	if err != nil {
		return fmt.Errorf("list appimages: %w", err)
	}

	for appIdx := range apps {
		if context.Bool("no-color") {
			fmt.Printf(formatter, apps[appIdx])
			continue
		}

		fmt.Printf(formatter, tui.Yellow(apps[appIdx]))
	}

	return err
}

func searchAppImagesCliContextWrapper(_ *cli.Context) error {
	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	mirror := appmanConfig.MirrorRoot
	err = search.WithCli(mirror)

	return err
}

func upgradeAppImageCliContextWrapper(c *cli.Context) error {
	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	_, err = appimage.Upgrade(c.Context, *appmanConfig, false)
	if err != nil {
		return fmt.Errorf("upgrade appimages: %w", err)
	}

	return nil
}

func configCliContextWrapper(_ *cli.Context) error {
	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	_, err = config.NewAppmanConfigInteractive(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("interactive config: %w", err)
	}

	return nil
}

func daemonCliContextWrapper(context *cli.Context) error {
	if context.Bool("install") {
		err := daemon.SetupToRunThroughSystemd()
		if err != nil {
			return fmt.Errorf("setup systemd: %w", err)
		}
		return nil
	}

	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	daemon.Sync(func() ([]string, error) {
		return appimage.Upgrade(context.Context, *appmanConfig, true)
	})

	return nil
}

func selfUpdateCliContextWrapper(c *cli.Context) error {
	if BuildSource != "github" {
		return nil
	}

	ex, err := os.Executable()
	if err != nil {
		return fmt.Errorf("get executable path: %w", err)
	}

	updateCheckURL := DefaultUpdateURLPrefix + "/appman-release-metadata"

	latestVersion, err := fetchLatestVersion(c.Context, updateCheckURL)
	if err != nil {
		fmt.Println("Failed to check for updates.")
		return fmt.Errorf("check for updates: %w", err)
	}

	if latestVersion == BuildVersion {
		fmt.Println(tui.Green("You are already up-to-date!"))
		return nil
	}

	fmt.Printf("Updates found %s -> %s\n", tui.Yellow(BuildVersion), tui.Green(latestVersion))

	if !c.Bool("silent") {
		if !confirmDownload() {
			return exceptions.ErrSilenceRequested
		}
	}

	return performSelfUpdate(c.Context, ex, latestVersion)
}

func fetchLatestVersion(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("execute request: %w", err)
	}

	defer func() { _ = r.Body.Close() }()

	newVersionBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	return strings.TrimRight(string(newVersionBytes), "\n"), nil
}

func confirmDownload() bool {
	fmt.Println("Downloading latest version of appman")

	confirmDownload := false
	confirmDownloadPrompt := &survey.Confirm{
		Message: "Proceed?",
	}
	_ = survey.AskOne(confirmDownloadPrompt, &confirmDownload)

	return confirmDownload
}

func performSelfUpdate(_ context.Context, ex, _ string) error {
	arch := runtime.GOARCH
	updateURL := fmt.Sprintf("%s/appman-%s", DefaultUpdateURLPrefix, arch)

	tempDestination := ex + ".tmp"
	_ = os.Remove(tempDestination)

	if helpers.CheckIfFileExists(tempDestination) {
		return fmt.Errorf("temp file %s already exists", tempDestination)
	}

	err := tui.DownloadFileWithProgressBar(updateURL, tempDestination, "appman")
	if err != nil {
		return fmt.Errorf("download update: %w", err)
	}

	err = os.Remove(ex)
	if err != nil {
		return fmt.Errorf("remove old executable: %w", err)
	}

	err = os.Rename(tempDestination, ex)
	if err != nil {
		return fmt.Errorf("rename new executable: %w", err)
	}

	return nil
}
