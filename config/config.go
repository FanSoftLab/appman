// Package config handles appman configuration management.
// Configuration is stored as JSON in ~/.config/appman/config.json.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"appman/internal/githubutil"
	"strings"

	"appman/daemon"
	"appman/internal/helpers"
	"github.com/AlecAivazis/survey/v2"

	"github.com/adrg/xdg"
)

const (
	// DefaultLocalStore is the default directory for storing AppImages.
	DefaultLocalStore = "~/.local/applications"
	// ConfigFormatVersion is written into config.json.
	ConfigFormatVersion = 1
)

// Store holds the appman configuration settings (JSON on disk).
type Store struct {
	Version          int    `json:"version"`
	Mirror           string `json:"mirror"`
	MirrorRoot       string `json:"mirror_root"`
	LocalStore       string `json:"local_store"`
	IconStore        string `json:"icon_store"`
	IndexStore       string `json:"index_store"`
	ApplicationStore string `json:"application_store"`
	CustomIconTheme  bool   `json:"custom_icon_theme"`
	Integrate        string `json:"integrate"`
	AppImageSuffix   string `json:"appimage_suffix"`
	// GitHubToken authenticates GitHub API (higher rate limits).
	// Env GITHUB_TOKEN / GH_TOKEN / APPMAN_GITHUB_TOKEN override this when set.
	GitHubToken string `json:"github_token,omitempty"`
}

const (
	// IntegrateAlways enables desktop integration automatically.
	IntegrateAlways = "yes"
	// IntegrateNever disables desktop integration.
	IntegrateNever = "no"
	// IntegrateAsk prompts the user for desktop integration preference.
	IntegrateAsk = "ask"
)

// PopulateDefaults fills XDG-compliant default paths and mirrors.
func (store *Store) PopulateDefaults() error {
	configDir := filepath.Join(xdg.ConfigHome, "appman")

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

	applicationsStore, err := xdg.DataFile("applications")
	if err != nil {
		return fmt.Errorf("could not find XDG applications path: %w", err)
	}

	_ = os.MkdirAll(iconStore, 0o750)
	_ = os.MkdirAll(indexStore, 0o750)
	_ = os.MkdirAll(configDir, 0o750)

	store.Version = ConfigFormatVersion
	store.CustomIconTheme = false
	store.IconStore = iconStore
	store.LocalStore = localStore
	store.IndexStore = indexStore
	store.ApplicationStore = applicationsStore
	store.Integrate = IntegrateAsk
	store.AppImageSuffix = " (AppImage)"
	store.Mirror = "https://g.srev.in/get-appimage/%s/core.json"
	store.MirrorRoot = "https://g.srev.in/get-appimage"

	return nil
}

// mergeNonEmpty copies non-empty / non-zero fields from src into store.
func (store *Store) mergeNonEmpty(src Store) {
	if src.Version != 0 {
		store.Version = src.Version
	}
	if src.CustomIconTheme {
		store.CustomIconTheme = true
	}
	if src.IconStore != "" {
		store.IconStore = src.IconStore
	}
	if src.LocalStore != "" {
		store.LocalStore = src.LocalStore
	}
	if src.IndexStore != "" {
		store.IndexStore = src.IndexStore
	}
	if src.ApplicationStore != "" {
		store.ApplicationStore = src.ApplicationStore
	}
	if src.Mirror != "" {
		store.Mirror = src.Mirror
	}
	if src.MirrorRoot != "" {
		store.MirrorRoot = src.MirrorRoot
	}
	if src.Integrate != "" {
		store.Integrate = src.Integrate
	}
	// AppImageSuffix may be intentionally empty — always take from file when present
	store.AppImageSuffix = src.AppImageSuffix
	if src.GitHubToken != "" {
		store.GitHubToken = src.GitHubToken
	}
}

// Write writes the configuration as JSON to configPath.
func (store *Store) Write(configPath string) error {
	return store.write(configPath)
}

func (store *Store) write(configPath string) error {
	configPath = filepath.Clean(configPath)
	if store.Version == 0 {
		store.Version = ConfigFormatVersion
	}

	if err := os.MkdirAll(filepath.Dir(configPath), 0o750); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	data = append(data, '\n')

	// The file can hold a GitHub token: only the owner may read it.
	if err := helpers.WriteFileAtomic(configPath, data, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	logger.Debugf("Configuration written to %s", configPath)
	return nil
}

// NewAppmanDefaultConfig creates a fresh default configuration.
func NewAppmanDefaultConfig() (*Store, error) {
	appmanDefaultConfig := &Store{}
	if err := appmanDefaultConfig.PopulateDefaults(); err != nil {
		return nil, err
	}
	githubutil.SetConfigToken(appmanDefaultConfig.GitHubToken)
	return appmanDefaultConfig, nil
}

var (
	configCache     *Store
	configCacheErr  error
	configCacheOnce sync.Once
)

// NewAppmanConfig loads JSON config from configPath, or returns defaults if missing.
// Results are cached per process for performance (first call wins).
func NewAppmanConfig(configPath string) (*Store, error) {
	configCacheOnce.Do(func() {
		configCache, configCacheErr = loadAppmanConfig(configPath)
	})
	return configCache, configCacheErr
}

func loadAppmanConfig(configPath string) (*Store, error) {
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		logger.Debug("No configuration found. Fall back to defaults")
		return NewAppmanDefaultConfig()
	}

	configPath = filepath.Clean(configPath)
	raw, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var custom Store
	if err := json.Unmarshal(raw, &custom); err != nil {
		return nil, fmt.Errorf("parse config JSON %s: %w", configPath, err)
	}

	defStore, err := NewAppmanDefaultConfig()
	if err != nil {
		return nil, err
	}
	if custom.GitHubToken != "" {
		restrictPermissions(configPath)
	}
	for _, p := range []*string{&custom.LocalStore, &custom.IconStore, &custom.IndexStore, &custom.ApplicationStore} {
		*p = ExpandHome(*p)
	}
	defStore.mergeNonEmpty(custom)
	if custom.LocalStore != "" && custom.IndexStore == "" {
		defStore.IndexStore = filepath.Join(defStore.LocalStore, "index")
	}
	if custom.LocalStore != "" && custom.IconStore == "" {
		defStore.IconStore = filepath.Join(defStore.LocalStore, "icons")
	}
	githubutil.SetConfigToken(defStore.GitHubToken)
	return defStore, nil
}

// restrictPermissions removes group and other access from a config file with a
// token. Older versions created it readable for everyone.
func restrictPermissions(path string) {
	if fi, err := os.Stat(path); err == nil && fi.Mode().Perm()&0o077 != 0 {
		if err := os.Chmod(path, 0o600); err != nil {
			logger.Warnf("Cannot restrict access to %s: %v", path, err)
		}
	}
}

// ExpandHome replaces a leading "~" with the home directory.
func ExpandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[1:])
}

// NewAppmanConfigInteractive prompts for settings and writes config JSON.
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

	integrate, err := promptIntegrate(cfg.Integrate)
	if err != nil {
		return nil, err
	}
	cfg.Integrate = integrate
	cfg.Version = ConfigFormatVersion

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
		if helpers.CheckIfDirectoryExists(str) {
			return nil
		}
		return errors.New("directory does not exist, or no sufficient permission to open directory")
	}))
	return whereToSave, err
}

func promptIntegrate(defaultVal string) (string, error) {
	if defaultVal == "" {
		defaultVal = IntegrateAsk
	}
	answer := defaultVal
	prompt := &survey.Select{
		Message: "Desktop integration default:",
		Options: []string{IntegrateAlways, IntegrateNever, IntegrateAsk},
		Default: defaultVal,
		Help:    "yes = always integrate, no = never, ask = prompt each install",
	}
	if err := helpers.AskOne(prompt, &answer); err != nil {
		return defaultVal, err
	}
	return answer, nil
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
