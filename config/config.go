// Package config handles appman configuration management.
// It provides functionality to load, create, and interactively configure appman settings
// including AppImage storage paths, mirror URLs, icon themes, and desktop integration preferences.
//
// Configuration is stored as an INI file in the XDG config directory (~/.config/appman/config.ini).
// The package supports migration from older configuration versions and provides
// an interactive setup wizard for first-time users.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"appman/daemon"
	"appman/internal/helpers"
	"github.com/AlecAivazis/survey/v2"

	"github.com/adrg/xdg"
	"gopkg.in/ini.v1"
)

const (
	// DefaultLocalStore is the default directory for storing AppImages.
	DefaultLocalStore = "~/.local/applications"
)

// Store holds the appman configuration settings.
type Store struct {
	Version           int
	Mirror            string
	MirrorRoot        string
	LocalStore        string
	IconStore         string
	IndexStore        string
	ApplicationStore  string
	CustomIconTheme   bool
	Integrate         string
	AppImageSuffix    string
}

const (
	// IntegrateAlways enables desktop integration automatically.
	IntegrateAlways = "yes"
	// IntegrateNever disables desktop integration.
	IntegrateNever = "no"
	// IntegrateAsk prompts the user for desktop integration preference.
	IntegrateAsk = "ask"
)

func (store *Store) PopulateDefaults() error {
	// Config directory: ~/.config/appman/
	configDir, err := xdg.ConfigFile("appman")
	if err != nil {
		return fmt.Errorf("could not find XDG config path: %w", err)
	}

	// Local store: ~/.local/applications/
	localStore := DefaultLocalStore
	if strings.HasPrefix(localStore, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("could not find home directory: %w", err)
		}
		localStore = filepath.Join(home, localStore[2:])
	}

	iconStore := filepath.Join(localStore, "icons")
	indexStore := filepath.Join(localStore, "index")

	// Application store (for .desktop files): ~/.local/share/applications/
	applicationsStore, err := xdg.DataFile("applications")
	if err != nil {
		return fmt.Errorf("could not find XDG applications path: %w", err)
	}

	_ = os.MkdirAll(iconStore, 0o750)
	_ = os.MkdirAll(indexStore, 0o750)
	_ = os.MkdirAll(configDir, 0o750)
	store.CustomIconTheme = false
	store.IconStore = iconStore
	store.LocalStore = localStore
	store.IndexStore = indexStore
	store.ApplicationStore = applicationsStore
	store.Version = 2
	store.Integrate = IntegrateAsk
	store.AppImageSuffix = " (AppImage)"
	store.Mirror = "https://g.srev.in/get-appimage/%s/core.json"
	store.MirrorRoot = "https://g.srev.in/get-appimage"

	return nil
}

func (store *Store) migrate(newStore Store, configCore *ini.Section) {
	if newStore.CustomIconTheme {
		store.CustomIconTheme = newStore.CustomIconTheme
	}

	if newStore.IconStore != "" {
		store.IconStore = newStore.IconStore
	}

	if newStore.LocalStore != "" {
		store.LocalStore = newStore.LocalStore
	}

	if newStore.IndexStore != "" {
		store.IndexStore = newStore.IndexStore
	}

	if newStore.ApplicationStore != "" {
		store.ApplicationStore = newStore.ApplicationStore
	}

	if newStore.Mirror != "" {
		store.Mirror = newStore.Mirror
	}

	if newStore.MirrorRoot != "" {
		store.MirrorRoot = newStore.MirrorRoot
	}

	// Allow explicit empty AppImageSuffix - check if key exists in config
	if configCore != nil && configCore.HasKey("AppImageSuffix") {
		store.AppImageSuffix = newStore.AppImageSuffix
	}
}

func (store *Store) write(configPath string) error {
	baseConfig := ini.Empty()
	appman := baseConfig.Section("Appman")
	appman.Key("Version").SetValue(strconv.Itoa(store.Version))
	appman.Key("Mirror").SetValue(store.Mirror)
	appman.Key("MirrorRoot").SetValue(store.MirrorRoot)
	appman.Key("ApplicationStore").SetValue(store.ApplicationStore)
	appman.Key("IconStore").SetValue(store.IconStore)
	appman.Key("LocalStore").SetValue(store.LocalStore)
	appman.Key("CustomIconTheme").SetValue(strconv.FormatBool(store.CustomIconTheme))
	appman.Key("Integrate").SetValue(store.Integrate)
	appman.Key("AppImageSuffix").SetValue(store.AppImageSuffix)

	logger.Debugf("Attempting to write INI v2 configuration into %s", configPath)

	// Validate config path to prevent path traversal (G304)
	configPath = filepath.Clean(configPath)

	configFile, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("create config file: %w", err)
	}

	logger.Debugf("Marshalling into configuration file")

	_, err = baseConfig.WriteTo(configFile)
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	err = configFile.Close()
	if err != nil {
		return fmt.Errorf("close config file: %w", err)
	}

	logger.Debugf("Configuration file written into '%s' successfully", configPath)

	return nil
}

// Write writes the configuration to the specified file path.
func (store *Store) Write(configPath string) error {
	return store.write(configPath)
}

// NewAppmanDefaultConfig creates a fresh configuration for appman from the pre-specified defaults.
// It populates XDG-compliant paths for data, icons, index, and applications directories,
// sets the default mirror to the Appman AppImage catalog, and configures integration to "ask" mode.
//
// Returns a pointer to a Store with all default values populated.
func NewAppmanDefaultConfig() (*Store, error) {
	appmanDefaultConfig := &Store{}
	if err := appmanDefaultConfig.PopulateDefaults(); err != nil {
		return nil, err
	}

	return appmanDefaultConfig, nil
}

// NewAppmanConfig creates a new configuration from the configuration file if it exists,
// otherwise returns the default configuration.
// It reads the INI file at configPath, parses the [Appman] section, and merges any
// custom values with defaults (migrating older configs if needed).
//
// Parameters:
//   - configPath: Path to the appman configuration INI file.
//
// Returns a pointer to a Store with merged configuration, or an error if the file
// exists but cannot be read or parsed.
func NewAppmanConfig(configPath string) (*Store, error) {
	customStore := &Store{}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		logger.Debug("No configuration found. Fall back to defaults")
		return NewAppmanDefaultConfig()
	}

	// Init new YAML decode
	// Validate config path to prevent path traversal (G304)
	configPath = filepath.Clean(configPath)

	configRaw, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	config, err := ini.Load(configRaw)
	if err != nil {
		return customStore, err
	}

	configCore := config.Section("Appman")

	customStore = &Store{
		Version:           configCore.Key("Version").MustInt(),
		Mirror:            configCore.Key("Mirror").String(),
		LocalStore:        configCore.Key("LocalStore").String(),
		IndexStore:        configCore.Key("IndexStore").String(),
		IconStore:         configCore.Key("IconStore").String(),
		ApplicationStore:  configCore.Key("ApplicationStore").String(),
		CustomIconTheme:   configCore.Key("CustomIconTheme").MustBool(),
		Integrate:         configCore.Key("Integrate").String(),
		AppImageSuffix:    configCore.Key("AppImageSuffix").String(),
	}
	defStore := &Store{}
	if err := defStore.PopulateDefaults(); err != nil {
		return nil, err
	}
	defStore.migrate(*customStore, configCore)

	return defStore, nil
}

// NewAppmanConfigInteractive creates a new configuration interactively by prompting the user.
// It loads existing configuration (or defaults), then prompts for:
//   - Auto-update via systemd service (if not already installed)
//   - Custom icon theme usage
//   - AppImage storage directory (validates existence and permissions)
//   - Default integration behavior (always/never/ask)
//
// The configuration is written to configPath. If auto-update is enabled, it also
// installs/starts the systemd user service.
//
// Parameters:
//   - configPath: Path where the configuration INI file will be written.
//
// Returns the created configuration Store, or an error if any prompt fails or
// the configuration cannot be written.
func NewAppmanConfigInteractive(configPath string) (*Store, error) {
	logger.Debug("Initializing survey for new appman config")

	cfg, err := NewAppmanConfig(configPath)
	if err != nil {
		return nil, err
	}

	autoUpdateEnabled, err := promptAutoUpdate()
	if err != nil {
		return nil, err
	}

	customIconThemesEnabled, err := promptCustomIconTheme()
	if err != nil {
		return nil, err
	}

	cfg.CustomIconTheme = customIconThemesEnabled

	localStore, err := promptLocalStore(cfg.LocalStore)
	if err != nil {
		return nil, err
	}

	cfg.LocalStore = localStore

	if err := setupStorePaths(cfg); err != nil {
		return nil, err
	}

	integrate, err := promptIntegration()
	if err != nil {
		return nil, err
	}

	cfg.Integrate = integrate

	logger.Debug(cfg)

	if err := cfg.Write(configPath); err != nil {
		return nil, err
	}

	if autoUpdateEnabled {
		if err := daemon.SetupToRunThroughSystemd(); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}

func promptAutoUpdate() (bool, error) {
	if _, err := os.Stat("/etc/systemd/user/appmand.service"); !os.IsNotExist(err) {
		return false, nil
	}

	autoUpdateEnabled := false
	prompt := &survey.Confirm{
		Message: "Do you want to enable auto-update?",
		Help:    "Auto update will install a systemd service which will periodically check for updates and install the latest version.",
	}

	if err := helpers.AskOne(prompt, &autoUpdateEnabled); err != nil {
		return false, err
	}

	return autoUpdateEnabled, nil
}

func promptCustomIconTheme() (bool, error) {
	customIconThemesEnabled := false
	prompt := &survey.Confirm{
		Message: "Do you use custom icon themes?",
		Help:    "Custom Icon Themes provide uniform icon themes for AppImages",
	}

	if err := helpers.AskOne(prompt, &customIconThemesEnabled); err != nil {
		return false, err
	}

	return customIconThemesEnabled, nil
}

func promptLocalStore(defaultPath string) (string, error) {
	whereToSave := ""
	prompt := &survey.Input{
		Message: "Path to store AppImage",
		Help:    "The place to store AppImages, appman will download the AppImages and store the index here",
		Default: defaultPath,
	}
	err := helpers.AskOne(prompt, &whereToSave, survey.WithValidator(func(ans interface{}) error {
		str, ok := ans.(string)
		if !ok {
			return errors.New("invalid input type")
		}

		dirExists := helpers.CheckIfDirectoryExists(str)
		if dirExists {
			return nil
		}

		return errors.New("directory does not exist, or no sufficient permission to open directory")
	}))

	return whereToSave, err
}

func setupStorePaths(cfg *Store) error {
	resolvedPath, err := filepath.EvalSymlinks(cfg.LocalStore)
	if err == nil {
		cfg.LocalStore = resolvedPath
	} else {
		logger.Warn(err)
	}

	cfg.IndexStore = filepath.Join(cfg.LocalStore, "index")
	cfg.IconStore = filepath.Join(cfg.LocalStore, "icons")

	for _, storePath := range []string{cfg.IndexStore, cfg.IconStore} {
		resolved, err := filepath.EvalSymlinks(storePath)
		if err == nil {
			switch storePath {
			case cfg.IndexStore:
				cfg.IndexStore = resolved
			case cfg.IconStore:
				cfg.IconStore = resolved
			}
		} else {
			logger.Warn(err)
		}
	}

	if err := os.MkdirAll(cfg.IndexStore, 0o750); err != nil {
		return fmt.Errorf("failed to create index store directory: %w", err)
	}

	if err := os.MkdirAll(cfg.IconStore, 0o750); err != nil {
		return fmt.Errorf("failed to create icon store directory: %w", err)
	}

	return nil
}

func promptIntegration() (string, error) {
	integrate := ""
	prompt := &survey.Select{
		Message: "Do you want to integrate AppImages by default?",
		Options: []string{IntegrateAlways, IntegrateNever, IntegrateAsk},
	}
	err := helpers.AskOne(prompt, &integrate)

	return integrate, err
}
