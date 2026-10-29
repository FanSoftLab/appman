package main

import (
	"encoding/json"
	stdctx "context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/AlecAivazis/survey/v2"

	"appman/appimage"
	"appman/catalog"
	"appman/config"
	"appman/daemon"
	"appman/exceptions"
	"appman/internal/githubutil"
	"appman/internal/helpers"
	"appman/search"
	"appman/tui"
	"appman/types"
	"github.com/urfave/cli/v2"
)

func installAppImageCliContextWrapper(context *cli.Context) error {
	appName := context.Args().First()

	// do not continue if we couldn't find the appname
	if appName == "" && !context.Bool("github") {
		fmt.Printf("%s  Cannot install: app name is required.\n   Example: appman install firefox\n", tui.Red("✗"))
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

	// update always targets a single app; use "upgrade" for all apps
	if appName == "" {
		fmt.Printf("%s  Cannot update: app name is required.\n   Update one app:  %s\n   Update all apps: %s\n",
			tui.Red("✗"),
			tui.Yellow("appman update <appname>"),
			tui.Yellow("appman upgrade"))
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
		fmt.Printf("%s  Cannot remove: app name is required.\n   Example: appman remove firefox\n", tui.Red("✗"))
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
		fmt.Printf("\n%s  No AppImages installed yet.\n   Install one with:  %s\n\n", tui.Blue("ℹ"), tui.Yellow("appman install <appname>"))
		return nil
	}

	// Sort alphabetically by executable name for predictable output
	sort.Slice(apps, func(i, j int) bool {
		return strings.ToLower(apps[i].Executable) < strings.ToLower(apps[j].Executable)
	})

	noColor := context.Bool("no-color")
	tbl := tui.NewTable(
		pick(noColor, "NAME", tui.Blue("NAME")),
		pick(noColor, "VERSION", tui.Blue("VERSION")),
		pick(noColor, "SIZE", tui.Blue("SIZE")),
		pick(noColor, "UPDATED", tui.Blue("UPDATED")),
	)
	for _, app := range apps {
		version := app.Version
		if version == "" {
			version = "—"
		}
		size := app.Size
		if size == "" {
			size = "—"
		}
		nameCol := app.Executable
		verCol := version
		if !noColor {
			nameCol = tui.Yellow(app.Executable)
			verCol = tui.Green(version)
		}
		tbl.AddRow(nameCol, verCol, size, helpers.FormatDisplayTime(app.UpdatedAt))
	}
	fmt.Printf("\n%s  Installed AppImages\n", tui.Blue("◆"))
	fmt.Println(tui.Blue(strings.Repeat("─", 56)))
	tbl.Render()
	fmt.Printf("\n%s  %d app(s) installed\n\n", tui.Blue("ℹ"), len(apps))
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
	// Prefer --name / -n, fall back to positional: appman search Obsidian
	name := context.String("name")
	if name == "" {
		name = context.Args().First()
	}
	category := context.String("category")
	listCats := context.Bool("list-categories")
	err = search.WithCliOptions(mirror, search.CliOptions{
		Query:           name,
		Category:        category,
		ListCategories:  listCats,
	})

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

	// upgrade is always non-interactive (apt-like); --dry-run only checks
	_, err = appimage.Upgrade(c.Context, *appmanConfig, true, c.Bool("dry-run") || c.Bool("check"))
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

	fmt.Printf("\n%s\n", tui.Blue("── Appman Configuration ──"))
	fmt.Printf("%s  %s\n\n", tui.Blue("Config file"), configPath)

	fmt.Printf("%s\n", tui.Yellow("Catalog"))
	fmt.Printf("  %-20s %s\n", "mirror", cfg.Mirror)
	fmt.Printf("  %-20s %s\n\n", "mirrorroot", cfg.MirrorRoot)

	fmt.Printf("%s\n", tui.Yellow("Storage"))
	fmt.Printf("  %-20s %s\n", "localstore", cfg.LocalStore)
	fmt.Printf("  %-20s %s\n", "iconstore", cfg.IconStore)
	fmt.Printf("  %-20s %s\n", "indexstore", cfg.IndexStore)
	fmt.Printf("  %-20s %s\n\n", "applicationstore", cfg.ApplicationStore)

	fmt.Printf("%s\n", tui.Yellow("Integration"))
	fmt.Printf("  %-20s %v\n", "customicontheme", cfg.CustomIconTheme)
	fmt.Printf("  %-20s %s\n", "integrate", cfg.Integrate)
	fmt.Printf("  %-20s %q\n\n", "appimagesuffix", cfg.AppImageSuffix)


	fmt.Printf("%s\n", tui.Yellow("GitHub"))
	tokDisplay := cfg.GitHubToken
	srcLabel := "config"
	if githubutil.TokenFromEnv() != "" {
		tokDisplay = githubutil.TokenFromEnv()
		srcLabel = "env (overrides config)"
	}
	fmt.Printf("  %-20s %s  [%s]\n\n", "github_token", githubutil.MaskToken(tokDisplay), srcLabel)

	fmt.Printf("%s  Set token:      %s\n", tui.Blue("ℹ"), tui.Yellow("appman config --set github_token=ghp_…"))
	fmt.Printf("%s  Change a value: %s\n", tui.Blue("ℹ"), tui.Yellow("appman config --set key=value"))
	fmt.Printf("%s  Reset to defaults: %s\n", tui.Blue("ℹ"), tui.Yellow("appman config --reset"))

	return nil
}

func setConfigValue(configPath, keyValue string) error {
	parts := strings.SplitN(keyValue, "=", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid format, use key=value")
	}
	key := normalizeConfigKey(parts[0])
	value := strings.TrimSpace(parts[1])

	cfg, err := config.NewAppmanConfig(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Update the specific field
	switch key {
	case "mirror":
		cfg.Mirror = value
	case "mirrorroot", "mirror_root":
		cfg.MirrorRoot = value
	case "localstore", "local_store":
		cfg.LocalStore = value
	case "iconstore", "icon_store":
		cfg.IconStore = value
	case "indexstore", "index_store":
		cfg.IndexStore = value
	case "applicationstore", "application_store":
		cfg.ApplicationStore = value
	case "customicontheme", "custom_icon_theme":
		cfg.CustomIconTheme = value == "true" || value == "1" || value == "yes"
	case "integrate":
		// Validate integrate value
		validIntegrate := map[string]bool{"yes": true, "no": true, "ask": true}
		if !validIntegrate[value] {
			return fmt.Errorf("invalid integrate value: %q (must be: yes, no, or ask)", value)
		}
		cfg.Integrate = value
	case "appimagesuffix", "appimage_suffix":
		cfg.AppImageSuffix = value
	case "githubtoken", "github_token", "github-token":
		cfg.GitHubToken = value
		githubutil.SetConfigToken(value)
	default:
		validKeys := []string{"mirror", "mirrorroot", "localstore", "iconstore", "indexstore", "applicationstore", "customicontheme", "integrate", "appimagesuffix", "github_token"}
		return fmt.Errorf("unknown config key: %q\nvalid keys: %s", key, strings.Join(validKeys, ", "))
	}

	// Write updated config
	if err := cfg.Write(configPath); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	display := value
	if key == "githubtoken" || key == "github_token" || key == "github-token" {
		display = githubutil.MaskToken(value)
	}
	fmt.Printf("%s  Updated %s = %s\n", tui.Green("✓"), tui.Yellow(key), display)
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

	fmt.Printf("%s  Configuration reset to defaults\n", tui.Green("✓"))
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
		return appimage.Upgrade(context.Context, *appmanConfig, true, context.Bool("dry-run") || context.Bool("check"))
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

func fetchLatestVersion(ctx stdctx.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	r, err := (&http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConnsPerHost: 100,
		},
	}).Do(req)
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

func performSelfUpdate(_ stdctx.Context, ex, _ string) error {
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

func infoAppImageCliContextWrapper(context *cli.Context) error {
	appName := context.Args().First()
	if appName == "" {
		fmt.Printf("%s  Cannot show info: app name is required.\n   Example: appman info firefox\n", tui.Red("✗"))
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

	apps, err := appimage.List(*appmanConfig)
	if err != nil {
		return fmt.Errorf("list appimages: %w", err)
	}

	var app *appimage.AppImage
	for i := range apps {
		if strings.EqualFold(apps[i].Executable, appName) {
			app = &apps[i]
			break
		}
	}

	if app == nil {
		fmt.Printf("%s  Cannot show info: %s is not installed.\n   Install with: %s\n",
			tui.Red("✗"), tui.Yellow(appName), tui.Yellow("appman install "+appName))
		return nil
	}

	formatDate := helpers.FormatDisplayTime

	sourceLabel := app.Source.Identifier
	switch app.Source.Identifier {
	case appimage.SourceGitHub:
		sourceLabel = "GitHub"
	case appimage.SourceAppmanIndex:
		sourceLabel = "Appman catalog"
	case appimage.SourceDirectURL:
		sourceLabel = "Direct URL"
	}
	if sourceLabel == "" {
		sourceLabel = "unknown"
	}

	fmt.Printf("\n%s %s\n\n", tui.Blue("── AppImage Info ──"), tui.Yellow(app.Executable))

	fmt.Printf("%s\n", tui.Yellow("General"))
	fmt.Printf("  %-16s %s\n", "Name", app.Executable)
	fmt.Printf("  %-16s %s\n", "Version", orDash(app.Version))
	fmt.Printf("  %-16s %s\n", "Size", orDash(app.Size))
	fmt.Printf("  %-16s %s\n", "Installed", formatDate(app.InstalledAt))
	fmt.Printf("  %-16s %s\n\n", "Updated", formatDate(app.UpdatedAt))

	fmt.Printf("%s\n", tui.Yellow("Location"))
	fmt.Printf("  %-16s %s\n", "AppImage", orDash(app.Filepath))
	fmt.Printf("  %-16s %s\n", "Icon", orDash(app.IconPath))
	fmt.Printf("  %-16s %s\n\n", "Desktop file", orDash(app.DesktopFile))

	fmt.Printf("%s\n", tui.Yellow("Source"))
	fmt.Printf("  %-16s %s\n", "Type", sourceLabel)
	if app.Source.Meta.Slug != "" {
		fmt.Printf("  %-16s %s\n", "Slug / URL", app.Source.Meta.Slug)
	}
	if app.Source.Meta.URL != "" {
		fmt.Printf("  %-16s %s\n", "URL", app.Source.Meta.URL)
	}
	if app.Source.Meta.CrawledOn != "" {
		fmt.Printf("  %-16s %s\n", "Crawled", formatDate(app.Source.Meta.CrawledOn))
	}
	fmt.Println()

	if len(app.UpdateHistory) > 0 {
		fmt.Printf("%s\n", tui.Yellow("Update history"))
		// Show newest first
		for i := len(app.UpdateHistory) - 1; i >= 0; i-- {
			entry := app.UpdateHistory[i]
			fmt.Printf("  %-14s  %s  %s\n", orDash(entry.Version), formatDate(entry.UpdatedAt), orDash(entry.Size))
		}
		fmt.Println()
	}

	fmt.Printf("%s  Update: %s\n", tui.Blue("ℹ"), tui.Yellow("appman update "+app.Executable))
	fmt.Printf("%s  Remove: %s\n", tui.Blue("ℹ"), tui.Yellow("appman remove "+app.Executable))

	return nil
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func pick(noColor bool, plain, colored string) string {
	if noColor {
		return plain
	}
	return colored
}

func historyAppImageCliContextWrapper(context *cli.Context) error {
	appName := context.Args().First()

	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	events, err := appimage.CollectHistory(*appmanConfig, appName)
	if err != nil {
		return fmt.Errorf("collect history: %w", err)
	}

	if appName != "" && len(events) == 0 {
		apps, listErr := appimage.List(*appmanConfig)
		if listErr == nil {
			found := false
			for _, a := range apps {
				if strings.EqualFold(a.Executable, appName) {
					found = true
					break
				}
			}
			if !found {
				fmt.Printf("%s  Cannot show history: %s is not installed.\n   Install with: %s\n",
					tui.Red("✗"), tui.Yellow(appName), tui.Yellow("appman install "+appName))
				return nil
			}
		}
		fmt.Printf("%s  No history recorded for %s yet.\n", tui.Blue("ℹ"), tui.Yellow(appName))
		return nil
	}

	if len(events) == 0 {
		fmt.Printf("%s  No history yet — install or update an AppImage first.\n", tui.Blue("ℹ"))
		return nil
	}

	title := "All apps"
	if appName != "" {
		title = appName
	}
	fmt.Printf("\n%s %s\n\n", tui.Blue("── History ──"), tui.Yellow(title))

	tbl := tui.NewTable(
		tui.Blue("DATE"),
		tui.Blue("APP"),
		tui.Blue("VERSION"),
		tui.Blue("ACTION"),
		tui.Blue("SIZE"),
	)
	for _, e := range events {
		action := e.Action
		if action == "" {
			action = "update"
		}
		actionCol := action
		switch action {
		case appimage.HistoryActionInstall:
			actionCol = tui.Green(action)
		case appimage.HistoryActionUpdate:
			actionCol = tui.Yellow(action)
		}
		tbl.AddRow(
			helpers.FormatDisplayTime(e.UpdatedAt),
			tui.Yellow(e.App),
			orDash(e.Version),
			actionCol,
			orDash(e.Size),
		)
	}
	tbl.Render()


	fmt.Printf("\n%s  %d event(s)\n", tui.Blue("ℹ"), len(events))
	return nil
}

func repairAppImageCliContextWrapper(context *cli.Context) error {
	appName := context.Args().First()

	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}

	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	opts := appimage.RepairOptions{
		Executable: appName,
		FromGithub: context.Bool("github"),
		From:       context.String("from"),
	}

	if opts.FromGithub && opts.From == "" {
		fmt.Printf("%s  Cannot repair: --github requires --from owner/repo\n", tui.Red("✗"))
		return nil
	}

	repaired, err := appimage.Repair(*appmanConfig, opts)
	if err != nil {
		return err
	}

	if len(repaired) == 0 && appName == "" {
		fmt.Printf("%s  Nothing to repair — all install profiles look OK.\n", tui.Blue("ℹ"))
	} else if len(repaired) > 0 && appName == "" {
		fmt.Printf("\n%s  Repaired %d app(s)\n", tui.Green("✓"), len(repaired))
	}

	return nil
}


// ── Export / Import ─────────────────────────────────────────

// exportManifest is the on-disk format for appman export/import.
type exportManifest struct {
	Format     string           `json:"format"`
	Version    int              `json:"version"`
	ExportedAt string           `json:"exported_at"`
	Apps       []exportAppEntry `json:"apps"`
}

type exportAppEntry struct {
	Executable string `json:"executable"`
	Version    string `json:"version,omitempty"`
	Source     string `json:"source,omitempty"`
	Slug       string `json:"slug,omitempty"`
	From       string `json:"from,omitempty"`
	Integrated bool   `json:"integrated,omitempty"`
}

func exportAppImageCliContextWrapper(context *cli.Context) error {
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
		fmt.Printf("\n%s  No AppImages installed — nothing to export.\n\n", tui.Blue("ℹ"))
		return nil
	}

	sort.Slice(apps, func(i, j int) bool {
		return strings.ToLower(apps[i].Executable) < strings.ToLower(apps[j].Executable)
	})

	manifest := exportManifest{
		Format:     "appman-export",
		Version:    1,
		ExportedAt: time.Now().Format(time.RFC3339),
		Apps:       make([]exportAppEntry, 0, len(apps)),
	}
	for _, app := range apps {
		e := exportAppEntry{
			Executable: app.Executable,
			Version:    app.Version,
			Source:     app.Source.Identifier,
			Slug:       app.Source.Meta.Slug,
			Integrated: app.Integrated,
		}
		if app.Source.Identifier == appimage.SourceDirectURL {
			e.From = app.Source.Meta.URL
			if e.From == "" {
				e.From = app.Source.Meta.Slug
			}
		}
		manifest.Apps = append(manifest.Apps, e)
	}

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal export: %w", err)
	}
	data = append(data, '\n')

	outPath := context.Args().First()
	if outPath == "" {
		outPath = context.String("output")
	}
	if outPath == "" || outPath == "-" {
		_, err = os.Stdout.Write(data)
		return err
	}

	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}

	fmt.Printf("\n%s  Exported %s app(s) → %s\n", tui.Green("✓"), tui.Yellow(fmt.Sprintf("%d", len(manifest.Apps))), tui.Blue(outPath))
	fmt.Printf("   %s  Import:  %s\n\n", tui.Blue("ℹ"), tui.Yellow("appman import "+outPath))
	return nil
}

func importAppImageCliContextWrapper(context *cli.Context) error {
	path := context.Args().First()
	if path == "" {
		fmt.Printf("\n%s  Cannot import: file path is required.\n   Example:  %s\n\n",
			tui.Red("✗"), tui.Yellow("appman import apps.json"))
		return nil
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	var manifest exportManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	if len(manifest.Apps) == 0 {
		fmt.Printf("\n%s  No apps in export file.\n\n", tui.Yellow("ℹ"))
		return nil
	}

	useLatest := context.Bool("latest")
	yes := context.Bool("yes")

	appmanConfigPath, err := config.GetPath()
	if err != nil {
		return fmt.Errorf("get config path: %w", err)
	}
	appmanConfig, err := config.NewAppmanConfig(appmanConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	mode := "pinned versions from file"
	if useLatest {
		mode = "latest available versions"
	}

	fmt.Printf("\n%s  Import %s\n", tui.Blue("◆"), tui.Yellow(path))
	fmt.Printf("   Apps:  %s\n", tui.Green(fmt.Sprintf("%d", len(manifest.Apps))))
	fmt.Printf("   Mode:  %s\n\n", tui.Yellow(mode))

	if !yes {
		fmt.Printf("%s  Continue? [y/N] ", tui.Blue("?"))
		var line string
		_, _ = fmt.Scanln(&line)
		line = strings.TrimSpace(strings.ToLower(line))
		if line != "y" && line != "yes" {
			fmt.Printf("\n%s  Import cancelled.\n\n", tui.Yellow("ℹ"))
			return nil
		}
		fmt.Println()
	}

	// Hoist List() out of loop — build O(1) lookup map once
	installed, _ := appimage.List(*appmanConfig)
	installedMap := make(map[string]bool, len(installed))
	for _, a := range installed {
		installedMap[strings.ToLower(a.Executable)] = true
	}

	var ok, skip, fail int
	for i, entry := range manifest.Apps {
		name := strings.TrimSpace(entry.Executable)
		if name == "" {
			fail++
			continue
		}

		fmt.Printf("%s  [%d/%d] %s", tui.Blue("◆"), i+1, len(manifest.Apps), tui.Yellow(name))
		if entry.Version != "" && !useLatest {
			fmt.Printf("  %s", tui.Green("("+entry.Version+")"))
		} else if useLatest {
			fmt.Printf("  %s", tui.Blue("(latest)"))
		}
		fmt.Println()

		// Skip if already installed with same executable
		already := installedMap[strings.ToLower(name)]
		if already && !context.Bool("reinstall") {
			fmt.Printf("   %s  already installed — skip\n\n", tui.Green("✓"))
			skip++
			continue
		}

		opts := types.InstallOptions{
			Name:        name,
			Executable:  name,
			Silent:      context.Bool("silent"),
			SelectFirst: true,
		}
		if !useLatest && entry.Version != "" {
			opts.Version = entry.Version
		}
		if entry.Integrated {
			opts.ForceIntegrate = true
		}

		switch entry.Source {
		case appimage.SourceGitHub:
			opts.FromGithub = true
			opts.From = entry.Slug
			if opts.From == "" {
				opts.From = entry.From
			}
		case appimage.SourceDirectURL:
			opts.From = entry.From
			if opts.From == "" {
				opts.From = entry.Slug
			}
		default:
			// catalog / unknown — install by name from Appman index
			opts.FromGithub = false
			opts.From = ""
		}

		// If GitHub slug missing but source was github, try catalog by name
		if opts.FromGithub && opts.From == "" {
			opts.FromGithub = false
		}

		err := appimage.Install(context.Context, opts, *appmanConfig)
		if err != nil {
			// Catalog miss → try as plain name once more without github
			if opts.FromGithub {
				fmt.Printf("   %s  GitHub failed, trying catalog…\n", tui.Blue("ℹ"))
				opts.FromGithub = false
				opts.From = ""
				err = appimage.Install(context.Context, opts, *appmanConfig)
			}
		}
		if err != nil {
			fmt.Printf("   %s  %s\n\n", tui.Red("✗"), err.Error())
			fail++
			continue
		}
		fmt.Printf("   %s  done\n\n", tui.Green("✓"))
		ok++
	}

	fmt.Printf("%s  Import finished\n", tui.Blue("◆"))
	fmt.Printf("   %s installed  ·  %s skipped  ·  %s failed\n\n",
		tui.Green(fmt.Sprintf("%d", ok)),
		tui.Yellow(fmt.Sprintf("%d", skip)),
		tui.Red(fmt.Sprintf("%d", fail)),
	)
	if fail > 0 {
		return fmt.Errorf("%d app(s) failed to install", fail)
	}
	return nil
}


// ── Catalog commands ─────────────────────────────────────────

func catalogManagerFromConfig() (*catalog.Manager, error) {
	configPath, err := config.GetPath()
	if err != nil {
		return nil, err
	}
	cfg, err := config.NewAppmanConfig(configPath)
	if err != nil {
		return nil, err
	}
	return catalog.NewManager(cfg.LocalStore)
}

func catalogListCli(c *cli.Context) error {
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	officialCount := -1
	if cfgPath, err := config.GetPath(); err == nil {
		if cfg, err := config.NewAppmanConfig(cfgPath); err == nil {
			officialCount = catalog.CountOfficialApps(cfg.MirrorRoot)
		}
	}
	rows, err := m.StatusWithOfficialCount(officialCount)
	if err != nil {
		return err
	}

	fmt.Printf("\n%s  Application catalogs\n", tui.Blue("◆"))
	fmt.Println(tui.Blue(strings.Repeat("─", 72)))
	fmt.Printf("  %s  %s  %s  %s  %s  %s\n",
		tui.Blue(padRight("SOURCE", 10)),
		tui.Blue(padRight("PRI", 5)),
		tui.Blue(padRight("ID", 14)),
		tui.Blue(padRight("APPS", 6)),
		tui.Blue(padRight("STATUS", 10)),
		tui.Blue("ORIGIN"),
	)
	fmt.Println(tui.Blue(strings.Repeat("─", 72)))

	remotePri := 0
	for _, r := range rows {
		st := tui.Red("disabled")
		if r.Enabled {
			st = tui.Green("enabled")
		}
		apps := "—"
		if r.Apps >= 0 {
			apps = tui.Green(fmt.Sprintf("%d", r.Apps))
		}
		origin := r.Origin
		if len(origin) > 36 {
			origin = origin[:33] + "…"
		}
		pri := "—"
		src := r.Source
		if r.Source == "remote" {
			remotePri++
			pri = fmt.Sprintf("%d", remotePri)
			src = tui.Yellow(r.Source)
		} else if r.Source == "personal" {
			pri = "0"
			src = tui.Yellow(r.Source)
		} else if r.Source == "official" {
			pri = "last"
			src = tui.Blue(r.Source)
		}
		fmt.Printf("  %s  %s  %s  %s  %s  %s\n",
			tui.PadRight(src, 10),
			tui.PadRight(pri, 5),
			tui.PadRight(r.ID, 14),
			tui.PadRight(apps, 6),
			tui.PadRight(st, 10),
			origin,
		)
	}

	s, _ := m.Settings()
	fmt.Println(tui.Blue(strings.Repeat("─", 72)))
	if !s.AnyEnabled() {
		fmt.Printf("%s  All catalogs are disabled — enable one to search/install.\n", tui.Yellow("!"))
	}
	fmt.Printf("%s  Priority: %s → %s → %s\n",
		tui.Blue("ℹ"),
		tui.Yellow("personal"),
		tui.Yellow("remotes"),
		tui.Yellow("official"),
	)
	fmt.Printf("   Manage:  %s\n", tui.Yellow("appman catalog enable|disable|add|remove|move|edit|personal"))
	fmt.Printf("   Help:    %s\n\n", tui.Yellow("appman catalog --help"))
	return nil
}


func catalogEnableCli(c *cli.Context) error {
	target := c.Args().First()
	if target == "" {
		fmt.Printf("%s  Cannot enable: specify official | personal | <remote-id>\n", tui.Red("✗"))
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	if err := m.Enable(target); err != nil {
		return err
	}
	fmt.Printf("%s  Enabled %s\n", tui.Green("✓"), tui.Yellow(target))
	return nil
}

func catalogDisableCli(c *cli.Context) error {
	target := c.Args().First()
	if target == "" {
		fmt.Printf("%s  Cannot disable: specify official | personal | <remote-id>\n", tui.Red("✗"))
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	if err := m.Disable(target); err != nil {
		return err
	}
	fmt.Printf("%s  Disabled %s\n", tui.Green("✓"), tui.Yellow(target))
	return nil
}

func catalogAddCli(c *cli.Context) error {
	origin := c.Args().First()
	if origin == "" {
		fmt.Printf("%s  Cannot add catalog: URL or path required.\n   Example: appman catalog add https://github.com/user/repo\n", tui.Red("✗"))
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	meta, err := catalog.AddRemote(m.Paths, origin, c.String("name"), true)
	if err != nil {
		return err
	}
	fmt.Printf("%s  Remote catalog added: %s\n   Origin: %s\n", tui.Green("✓"), tui.Yellow(meta.ID), meta.Origin)
	return nil
}

func catalogRemoveRemoteCli(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		fmt.Printf("%s  Cannot remove catalog: remote catalog id required.\n", tui.Red("✗"))
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	if err := catalog.RemoveRemote(m.Paths, id); err != nil {
		return err
	}
	fmt.Printf("%s  Removed remote catalog %s\n", tui.Green("✓"), tui.Yellow(id))
	return nil
}

func catalogUpdateCli(c *cli.Context) error {
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	s, err := m.Settings()
	if err != nil {
		return err
	}
	id := c.Args().First()
	ids := []string{}
	if id != "" {
		ids = append(ids, id)
	} else {
		for _, r := range s.Remotes {
			ids = append(ids, r.ID)
		}
	}
	if len(ids) == 0 {
		fmt.Printf("%s  No remote catalogs to update.\n", tui.Blue("ℹ"))
		return nil
	}
	for _, id := range ids {
		if err := catalog.UpdateRemote(m.Paths, id); err != nil {
			fmt.Printf("%s  %s: %s\n", tui.Red("✗"), id, err.Error())
			continue
		}
		fmt.Printf("%s  Updated %s\n", tui.Green("✓"), tui.Yellow(id))
	}
	return nil
}

func catalogImportCli(c *cli.Context) error {
	origin := c.Args().First()
	if origin == "" {
		fmt.Printf("%s  Cannot import catalog: URL or path required.\n", tui.Red("✗"))
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	if c.Bool("as-personal") {
		added, skipped, err := catalog.ImportIntoPersonal(m.Paths, origin, c.Bool("force"))
		if err != nil {
			return err
		}
		fmt.Printf("%s  Imported into personal catalog: %d added, %d skipped\n",
			tui.Green("✓"), added, skipped)
		return nil
	}
	meta, err := catalog.AddRemote(m.Paths, origin, c.String("name"), true)
	if err != nil {
		return err
	}
	fmt.Printf("%s  Imported as remote catalog %s\n", tui.Green("✓"), tui.Yellow(meta.ID))
	return nil
}

func catalogPersonalShowCli(c *cli.Context) error {
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	doc, err := catalog.LoadPersonal(m.Paths)
	if err != nil {
		return err
	}

	verbose := c.Bool("verbose")

	fmt.Printf("\n%s  Personal catalog  ·  %s\n",
		tui.Blue("◆"), tui.Green(fmt.Sprintf("%d apps", len(doc.Apps))))

	if len(doc.Apps) == 0 {
		fmt.Println(tui.Blue(strings.Repeat("─", 56)))
		fmt.Printf("%s  Empty — add with:\n", tui.Blue("ℹ"))
		fmt.Printf("   %s\n\n", tui.Yellow("appman catalog personal add --slug owner/repo"))
		return nil
	}

	apps := make([]catalog.Entry, len(doc.Apps))
	copy(apps, doc.Apps)
	sort.Slice(apps, func(i, j int) bool {
		a, b := personalEntryLabel(apps[i]), personalEntryLabel(apps[j])
		return strings.ToLower(a) < strings.ToLower(b)
	})

	if verbose {
		// Card-style: one app per block, easy to scan
		fmt.Println(tui.Blue(strings.Repeat("─", 64)))
		for i, e := range apps {
			if i > 0 {
				fmt.Println()
			}
			name := personalEntryLabel(e)
			ver := personalEntryVersion(e)
			src := personalEntrySourceShort(e)
			fmt.Printf("  %s  %s  %s\n",
				tui.Yellow(name),
				tui.Green(ver),
				tui.Blue(src),
			)
			if sum := catalog.TruncateSummary(e.Summary, 72); sum != "" {
				fmt.Printf("  %s\n", sum)
			}
			if len(e.Categories) > 0 {
				cats := strings.Join(e.Categories, " · ")
				if len([]rune(cats)) > 56 {
					cats = string([]rune(cats)[:55]) + "…"
				}
				fmt.Printf("  %s\n", tui.Blue(cats))
			}
		}
		fmt.Println(tui.Blue(strings.Repeat("─", 64)))
		fmt.Printf("%s  Refresh: %s\n\n", tui.Blue("ℹ"), tui.Yellow("appman catalog personal refresh"))
		return nil
	}

	// Compact table
	nameW, verW, srcW := 4, 7, 6
	for _, e := range apps {
		nameW = maxInt(nameW, displayWidth(personalEntryLabel(e)))
		verW = maxInt(verW, displayWidth(personalEntryVersion(e)))
		srcW = maxInt(srcW, displayWidth(personalEntrySourceShort(e)))
	}
	if nameW > 22 {
		nameW = 22
	}
	if verW > 16 {
		verW = 16
	}
	if srcW > 28 {
		srcW = 28
	}

	sep := strings.Repeat("─", nameW+verW+srcW+8)
	fmt.Println(tui.Blue(sep))
	fmt.Printf("  %s  %s  %s\n",
		tui.Blue(padRight("NAME", nameW)),
		tui.Blue(padRight("VERSION", verW)),
		tui.Blue("SOURCE"),
	)
	fmt.Println(tui.Blue(sep))

	for _, e := range apps {
		name := truncateRunes(personalEntryLabel(e), nameW)
		ver := truncateRunes(personalEntryVersion(e), verW)
		src := truncateRunes(personalEntrySourceShort(e), srcW)
		fmt.Printf("  %s  %s  %s\n",
			tui.Yellow(padRight(name, nameW)),
			tui.Green(padRight(ver, verW)),
			src,
		)
	}

	fmt.Println(tui.Blue(sep))
	fmt.Printf("%s  Details: %s   ·   Refresh: %s\n\n",
		tui.Blue("ℹ"),
		tui.Yellow("appman catalog personal list -v"),
		tui.Yellow("appman catalog personal refresh"),
	)
	return nil
}

func personalEntryLabel(e catalog.Entry) string {
	if e.Executable != "" {
		return e.Executable
	}
	if e.Name != "" {
		return e.Name
	}
	return e.ID
}

func personalEntryVersion(e catalog.Entry) string {
	if e.Version == "" {
		return "—"
	}
	return e.Version
}

// personalEntrySourceShort: owner/repo without github: prefix for cleaner columns.
func personalEntrySourceShort(e catalog.Entry) string {
	if e.Source.Slug != "" {
		return e.Source.Slug
	}
	if e.Source.URL != "" {
		return "url"
	}
	if e.Source.Type != "" {
		return e.Source.Type
	}
	return "—"
}

func padRight(s string, width int) string {
	w := displayWidth(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func displayWidth(s string) int {
	return len([]rune(s))
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return string(r[:max-1]) + "…"
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func catalogPersonalRefreshCli(c *cli.Context) error {
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	if !githubutil.HasToken() {
		fmt.Printf("%s  No GitHub token — unauthenticated limit is low (~60 req/h).\n", tui.Yellow("!"))
		fmt.Printf("   export GITHUB_TOKEN=ghp_…   (or GH_TOKEN / APPMAN_GITHUB_TOKEN)\n\n")
	} else {
		fmt.Printf("%s  Using GitHub token from environment\n", tui.Green("✓"))
	}

	fmt.Printf("%s  Refreshing personal catalog from GitHub…\n", tui.Blue("◆"))
	fmt.Println(tui.Blue(strings.Repeat("─", 64)))

	updated, skipped, failed, _ := catalog.RefreshPersonalFromGitHub(stdctx.Background(), m.Paths, func(ev catalog.RefreshEvent) {
		switch ev.Status {
		case "updated":
			fmt.Printf("  %s  %-18s  %s\n", tui.Green("✓"), tui.Yellow(ev.Name), tui.Green(ev.Version))
			if ev.Summary != "" {
				fmt.Printf("      %s\n", ev.Summary)
			}
		case "unchanged":
			fmt.Printf("  %s  %-18s  %s  (no changes)\n", tui.Blue("·"), tui.Yellow(ev.Name), ev.Version)
		case "skipped":
			fmt.Printf("  %s  %-18s  skipped (%s)\n", tui.Blue("·"), tui.Yellow(ev.Name), ev.Error)
		case "failed":
			fmt.Printf("  %s  %-18s  %s\n", tui.Red("✗"), tui.Yellow(ev.Name), tui.Red(ev.Error))
		}
	})

	fmt.Println(tui.Blue(strings.Repeat("─", 64)))
	fmt.Printf("%s  Done: %s updated · %s unchanged/skipped · %s failed\n\n",
		tui.Green("✓"),
		tui.Green(fmt.Sprintf("%d", updated)),
		tui.Blue(fmt.Sprintf("%d", skipped)),
		tui.Red(fmt.Sprintf("%d", failed)),
	)
	return nil
}

func catalogPersonalAddCli(c *cli.Context) error {
	name := c.Args().First()
	slug := strings.TrimSpace(c.String("slug"))
	execName := strings.TrimSpace(c.String("executable"))
	if execName == "" {
		execName = name
	}

	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	_ = catalog.EnsurePersonalExists(m.Paths)

	var entry catalog.Entry
	if slug != "" {
		if strings.Count(slug, "/") != 1 {
			fmt.Printf("%s  Cannot add: --slug must be owner/repo\n", tui.Red("✗"))
			return nil
		}
		if execName == "" {
			parts := strings.Split(slug, "/")
			execName = parts[len(parts)-1]
		}
		entry = catalog.Entry{
			ID:         execName,
			Name:       execName,
			Executable: execName,
			Source:     catalog.Source{Type: "github", Slug: slug},
		}
		if err := catalog.EnrichEntryFromGitHub(stdctx.Background(), &entry); err != nil {
			fmt.Printf("%s  GitHub metadata: %s (continuing with minimal entry)\n", tui.Yellow("!"), err.Error())
		}
	} else if name != "" {
		entry, err = entryFromInstalled(name)
		if err != nil {
			fmt.Printf("%s  Cannot add: %s\n   Tip: appman catalog personal add --slug owner/repo [-e name]\n", tui.Red("✗"), err.Error())
			return nil
		}
	} else {
		fmt.Printf("%s  Cannot add: specify installed app name or --slug owner/repo\n", tui.Red("✗"))
		return nil
	}

	if err := catalog.PersonalAdd(m.Paths, entry); err != nil {
		return err
	}
	fmt.Printf("%s  Added %s (GitHub %s) to personal catalog\n",
		tui.Green("✓"), tui.Yellow(entry.Executable), tui.Blue(entry.Source.Slug))
	return nil
}


func catalogPersonalRemoveCli(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		fmt.Printf("%s  Cannot remove: app name required.\n", tui.Red("✗"))
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	if err := catalog.PersonalRemove(m.Paths, name); err != nil {
		return err
	}
	fmt.Printf("%s  Removed %s from personal catalog\n", tui.Green("✓"), tui.Yellow(name))
	return nil
}

func catalogPersonalClearCli(c *cli.Context) error {
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	if !c.Bool("yes") {
		fmt.Printf("%s  Clear entire personal catalog? [y/N] ", tui.Blue("?"))
		var line string
		_, _ = fmt.Scanln(&line)
		line = strings.TrimSpace(strings.ToLower(line))
		if line != "y" && line != "yes" {
			fmt.Printf("%s  Cancelled.\n", tui.Yellow("ℹ"))
			return nil
		}
	}
	if err := catalog.PersonalClear(m.Paths); err != nil {
		return err
	}
	fmt.Printf("%s  Personal catalog cleared\n", tui.Green("✓"))
	return nil
}

func catalogPersonalExportCli(c *cli.Context) error {
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	doc, err := catalog.LoadPersonal(m.Paths)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	out := c.Args().First()
	if out == "" || out == "-" {
		_, err = os.Stdout.Write(data)
		return err
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("%s  Wrote personal catalog → %s\n", tui.Green("✓"), tui.Blue(out))
	return nil
}

func entryFromInstalled(name string) (catalog.Entry, error) {
	configPath, err := config.GetPath()
	if err != nil {
		return catalog.Entry{}, err
	}
	cfg, err := config.NewAppmanConfig(configPath)
	if err != nil {
		return catalog.Entry{}, err
	}
	apps, err := appimage.List(*cfg)
	if err != nil {
		return catalog.Entry{}, err
	}
	for _, a := range apps {
		if !strings.EqualFold(a.Executable, name) {
			continue
		}
		// Personal catalog accepts GitHub-sourced apps only
		if a.Source.Identifier != appimage.SourceGitHub {
			return catalog.Entry{}, fmt.Errorf(
				"%s was not installed from GitHub — personal catalog only accepts GitHub apps (use: appman install --github -f owner/repo %s)",
				name, name)
		}
		slug := strings.TrimSpace(a.Source.Meta.Slug)
		if slug == "" || strings.Count(slug, "/") != 1 {
			return catalog.Entry{}, fmt.Errorf(
				"%s has no valid GitHub slug — run: appman repair %s --github -f owner/repo",
				name, name)
		}
		e := catalog.Entry{
			ID:         a.Executable,
			Name:       a.Executable,
			Executable: a.Executable,
			Version:    a.Version,
			Integrated: a.Integrated,
			Source:     catalog.Source{Type: "github", Slug: slug},
		}
		_ = catalog.EnrichEntryFromGitHub(stdctx.Background(), &e)
		return e, nil
	}
	return catalog.Entry{}, fmt.Errorf("%s is not installed — install it first", name)
}


func catalogEditRemoteCli(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		fmt.Printf("%s  Cannot edit: remote id required.\n   Example: appman catalog edit mycat --origin https://...\n", tui.Red("✗"))
		return nil
	}
	name, origin := c.String("name"), c.String("origin")
	if name == "" && origin == "" {
		fmt.Printf("%s  Cannot edit: specify --name and/or --origin.\n", tui.Red("✗"))
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	if err := m.EditRemote(id, name, origin); err != nil {
		return err
	}
	fmt.Printf("%s  Updated remote catalog %s\n", tui.Green("✓"), tui.Yellow(id))
	return nil
}

func catalogMoveCli(c *cli.Context) error {
	id := c.Args().First()
	dir := strings.ToLower(c.Args().Get(1))
	if id == "" || (dir != "up" && dir != "down") {
		fmt.Printf("%s  Cannot move: usage: appman catalog move <remote-id> up|down\n", tui.Red("✗"))
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	delta := 1
	if dir == "up" {
		delta = -1
	}
	if err := m.MoveRemote(id, delta); err != nil {
		return err
	}
	fmt.Printf("%s  Moved %s %s\n", tui.Green("✓"), tui.Yellow(id), dir)
	return nil
}

func catalogPriorityCli(c *cli.Context) error {
	id := c.Args().First()
	posStr := c.Args().Get(1)
	if id == "" || posStr == "" {
		fmt.Printf("%s  Cannot set priority: usage: appman catalog priority <remote-id> <n>\n", tui.Red("✗"))
		return nil
	}
	var pos int
	if _, err := fmt.Sscanf(posStr, "%d", &pos); err != nil || pos < 1 {
		fmt.Printf("%s  Cannot set priority: position must be a positive integer.\n", tui.Red("✗"))
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	if err := m.SetRemotePriority(id, pos); err != nil {
		return err
	}
	fmt.Printf("%s  Set %s priority to %d\n", tui.Green("✓"), tui.Yellow(id), pos)
	return nil
}

func catalogPersonalEditCli(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		fmt.Printf("%s  Cannot edit: app name required.\n", tui.Red("✗"))
		return nil
	}
	patch := entryPatchFromCLI(c)
	if !patch.HasAny() {
		// show current entry when no fields given
		m, err := catalogManagerFromConfig()
		if err != nil {
			return err
		}
		e, err := catalog.PersonalGet(m.Paths, name)
		if err != nil {
			return err
		}
		fmt.Printf("\n%s  %s", tui.Blue("◆"), catalog.FormatEntryDetail(e))
		fmt.Printf("%s  Edit with flags, e.g.:\n", tui.Blue("ℹ"))
		fmt.Printf("   appman catalog personal edit --summary \"...\" --categories \"Office,Utility\" %s\n", name)
		fmt.Printf("   appman catalog personal edit --slug owner/repo --homepage https://... %s\n\n", name)
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	if err := catalog.PersonalEdit(m.Paths, name, patch); err != nil {
		return err
	}
	e, _ := catalog.PersonalGet(m.Paths, name)
	fmt.Printf("%s  Updated personal entry\n%s", tui.Green("✓"), catalog.FormatEntryDetail(e))
	return nil
}



func catalogTargetArg(c *cli.Context, defaultPersonal bool) string {
	// last arg if looks like catalog id, else personal
	args := c.Args().Slice()
	if len(args) == 0 {
		if defaultPersonal {
			return catalog.IDPersonal
		}
		return catalog.IDPersonal
	}
	// for add: optional target as first arg when not a flag
	a := strings.TrimSpace(args[0])
	if a == "" || a == catalog.IDPersonal {
		return catalog.IDPersonal
	}
	// if first arg contains / it is not a catalog id
	if strings.Contains(a, "/") {
		return catalog.IDPersonal
	}
	return a
}

func catalogAppsListCli(c *cli.Context) error {
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	id := c.Args().First()
	if id == "" {
		id = catalog.IDPersonal
	}
	doc, err := catalog.LoadCatalogApps(m.Paths, id)
	if err != nil {
		return err
	}
	fmt.Printf("\n%s  Catalog %s — %d app(s)\n", tui.Blue("◆"), tui.Yellow(id), len(doc.Apps))
	fmt.Println(tui.Blue(strings.Repeat("─", 56)))
	if len(doc.Apps) == 0 {
		fmt.Printf("%s  Empty. Add: appman catalog apps add --slug owner/repo\n\n", tui.Blue("ℹ"))
		return nil
	}
	for _, e := range doc.Apps {
		fmt.Printf("  %-20s  github:%s\n", e.Executable, e.Source.Slug)
	}
	fmt.Println()
	return nil
}

func catalogAppsAddCli(c *cli.Context) error {
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	st, err := m.Settings()
	if err != nil {
		return err
	}
	id := c.Args().First()
	if id == "" {
		id = catalog.IDPersonal
	}
	slug := c.String("slug")
	execName := c.String("executable")
	if err := catalog.CatalogAddApp(m.Paths, st, id, slug, execName); err != nil {
		return err
	}
	if execName == "" {
		parts := strings.Split(slug, "/")
		execName = parts[len(parts)-1]
	}
	fmt.Printf("%s  Added %s → catalog %s\n", tui.Green("✓"), tui.Yellow(execName), tui.Blue(id))
	return nil
}

func catalogAppsRemoveCli(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		fmt.Printf("%s  Cannot remove: app name required.\n", tui.Red("✗"))
		return nil
	}
	id := c.Args().Get(1)
	if id == "" {
		id = catalog.IDPersonal
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	st, err := m.Settings()
	if err != nil {
		return err
	}
	if err := catalog.CatalogRemoveApp(m.Paths, st, id, name); err != nil {
		return err
	}
	fmt.Printf("%s  Removed %s from %s\n", tui.Green("✓"), tui.Yellow(name), tui.Blue(id))
	return nil
}

func catalogAppsEditCli(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		fmt.Printf("%s  Cannot edit: app name required.\n", tui.Red("✗"))
		return nil
	}
	id := c.Args().Get(1)
	if id == "" {
		id = catalog.IDPersonal
	}
	patch := entryPatchFromCLI(c)
	if !patch.HasAny() {
		fmt.Printf("%s  Cannot edit: specify at least one field to change (--summary, --categories, --slug, …)\n", tui.Red("✗"))
		return nil
	}
	m, err := catalogManagerFromConfig()
	if err != nil {
		return err
	}
	st, err := m.Settings()
	if err != nil {
		return err
	}
	if err := catalog.CatalogEditApp(m.Paths, st, id, name, patch); err != nil {
		return err
	}
	fmt.Printf("%s  Updated %s in %s\n", tui.Green("✓"), tui.Yellow(name), tui.Blue(id))
	return nil
}

// entryPatchFromCLI builds EntryPatch from common catalog edit flags.
func entryPatchFromCLI(c *cli.Context) catalog.EntryPatch {
	p := catalog.EntryPatch{
		Slug:       strings.TrimSpace(c.String("slug")),
		Executable: strings.TrimSpace(c.String("executable")),
		Name:       strings.TrimSpace(c.String("name")),
		Summary:    strings.TrimSpace(c.String("summary")),
		Categories: strings.TrimSpace(c.String("categories")),
		Homepage:   strings.TrimSpace(c.String("homepage")),
		Maintainer: strings.TrimSpace(c.String("maintainer")),
		Notes:      strings.TrimSpace(c.String("notes")),
		Version:    strings.TrimSpace(c.String("version")),
		URL:        strings.TrimSpace(c.String("url")),
	}
	// allow --summary="" via explicit clear flags
	if c.IsSet("summary") && p.Summary == "" {
		p.ClearSummary = true
	}
	if c.IsSet("categories") && p.Categories == "" {
		p.ClearCategories = true
	}
	if c.IsSet("homepage") && p.Homepage == "" {
		p.ClearHomepage = true
	}
	if c.IsSet("maintainer") && p.Maintainer == "" {
		p.ClearMaintainer = true
	}
	if c.IsSet("notes") && p.Notes == "" {
		p.ClearNotes = true
	}
	if c.IsSet("version") && p.Version == "" {
		p.ClearVersion = true
	}
	// description is alias for summary
	if d := strings.TrimSpace(c.String("description")); d != "" {
		p.Summary = d
		p.ClearSummary = false
	}
	return p
}



// normalizeConfigKey lowercases and strips _/- so AppImageSuffix / appimage_suffix match.
func normalizeConfigKey(key string) string {
	key = strings.TrimSpace(key)
	var b strings.Builder
	for _, r := range key {
		switch {
		case r == '_' || r == '-' || r == ' ':
			continue
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + ('a' - 'A'))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
