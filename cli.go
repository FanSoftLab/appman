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
	"time"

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
	}
	if err != nil {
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

	// If no app name provided, update all installed apps (like upgrade)
	if appName == "" {
		appmanConfigPath, err := config.GetPath()
		if err != nil {
			return fmt.Errorf("get config path: %w", err)
		}

		appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}

		_, err = appimage.Upgrade(context.Context, *appmanConfig, context.Bool("silent"))
		return err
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
	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	apps, err := appimage.List(*appmanConfig)
	if err != nil {
		return fmt.Errorf("list appimages: %w", err)
	}

	if len(apps) == 0 {
		fmt.Println("No AppImages installed")
		return nil
	}

	// Print header
	if context.Bool("no-color") {
		fmt.Printf("%-30s %-15s %s\n", "NAME", "VERSION", "UPDATED")
		fmt.Println(strings.Repeat("-", 80))
	} else {
		fmt.Printf("%-30s %-15s %s\n", tui.Blue("NAME"), tui.Blue("VERSION"), tui.Blue("UPDATED"))
		fmt.Println(tui.Blue(strings.Repeat("-", 80)))
	}

	for _, app := range apps {
		version := app.Version
		if version == "" {
			version = "unknown"
		}
		updatedAt := app.UpdatedAt
		if updatedAt == "" {
			updatedAt = "unknown"
		} else {
			// Try to format the date nicely
			if t, err := time.Parse(time.RFC3339, updatedAt); err == nil {
				updatedAt = t.Format("2006-01-02")
			}
		}

		if context.Bool("no-color") {
			fmt.Printf("%-30s %-15s %s\n", app.Executable, version, updatedAt)
		} else {
			fmt.Printf("%-30s %-15s %s\n", tui.Yellow(app.Executable), tui.Green(version), updatedAt)
		}
	}

	return nil
}

func searchAppImagesCliContextWrapper(context *cli.Context) error {
	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	mirror := appmanConfig.MirrorRoot
	name := context.String("name")
	err = search.WithCliAndName(mirror, name)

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

func configCliContextWrapper(context *cli.Context) error {
	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	// If no flags provided, show current config
	if !context.Bool("show") && context.String("set") == "" && !context.Bool("reset") {
		return showConfig(appmanConfigPath)
	}

	if context.Bool("show") {
		return showConfig(appmanConfigPath)
	}

	if context.String("set") != "" {
		return setConfigValue(appmanConfigPath, context.String("set"))
	}

	if context.Bool("reset") {
		return resetConfig(appmanConfigPath)
	}

	return nil
}

func showConfig(configPath string) error {
	cfg, err := config.NewAppmanConfig(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	fmt.Println("Appman Configuration")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("%-25s %s\n", "Config file:", configPath)
	fmt.Printf("%-25s %s\n", "Version:", fmt.Sprintf("%d", cfg.Version))
	fmt.Printf("%-25s %s\n", "Mirror:", cfg.Mirror)
	fmt.Printf("%-25s %s\n", "MirrorRoot:", cfg.MirrorRoot)
	fmt.Printf("%-25s %s\n", "LocalStore:", cfg.LocalStore)
	fmt.Printf("%-25s %s\n", "IconStore:", cfg.IconStore)
	fmt.Printf("%-25s %s\n", "IndexStore:", cfg.IndexStore)
	fmt.Printf("%-25s %s\n", "ApplicationStore:", cfg.ApplicationStore)
	fmt.Printf("%-25s %v\n", "CustomIconTheme:", cfg.CustomIconTheme)
	fmt.Printf("%-25s %s\n", "Integrate:", cfg.Integrate)
	fmt.Printf("%-25s %q\n", "AppImageSuffix:", cfg.AppImageSuffix)

	return nil
}

func setConfigValue(configPath, keyValue string) error {
	parts := strings.SplitN(keyValue, "=", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid format, use key=value")
	}
	key := strings.ToLower(strings.TrimSpace(parts[0]))
	value := strings.TrimSpace(parts[1])

	cfg, err := config.NewAppmanConfig(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Update the specific field
	switch key {
	case "mirror":
		cfg.Mirror = value
	case "mirrorroot":
		cfg.MirrorRoot = value
	case "localstore":
		cfg.LocalStore = value
	case "iconstore":
		cfg.IconStore = value
	case "indexstore":
		cfg.IndexStore = value
	case "applicationstore":
		cfg.ApplicationStore = value
	case "customicontheme":
		cfg.CustomIconTheme = value == "true" || value == "1" || value == "yes"
	case "integrate":
		// Validate integrate value
		validIntegrate := map[string]bool{"yes": true, "no": true, "ask": true}
		if !validIntegrate[value] {
			return fmt.Errorf("invalid integrate value: %q (must be: yes, no, or ask)", value)
		}
		cfg.Integrate = value
	case "appimagesuffix":
		cfg.AppImageSuffix = value
	default:
		validKeys := []string{"mirror", "mirrorroot", "localstore", "iconstore", "indexstore", "applicationstore", "customicontheme", "integrate", "appimagesuffix"}
		return fmt.Errorf("unknown config key: %q\nvalid keys: %s", key, strings.Join(validKeys, ", "))
	}

	// Write updated config
	if err := cfg.Write(configPath); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	fmt.Printf("✓ Updated %s = %s\n", key, value)
	return nil
}

func resetConfig(configPath string) error {
	cfg := &config.Store{}
	if err := cfg.PopulateDefaults(); err != nil {
		return fmt.Errorf("populate defaults: %w", err)
	}

	if err := cfg.Write(configPath); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	fmt.Println("Configuration reset to defaults")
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
	_ = helpers.AskOne(confirmDownloadPrompt, &confirmDownload)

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
