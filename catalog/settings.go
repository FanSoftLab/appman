package catalog

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// LoadSettings reads catalogs.json or returns defaults.
func LoadSettings(paths Paths) (Settings, error) {
	data, err := os.ReadFile(paths.SettingsFile)
	if err != nil {
		if os.IsNotExist(err) {
			s := DefaultSettings()
			_ = SaveSettings(paths, s)
			return s, nil
		}
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, err
	}
	// normalize nil slice
	if s.Remotes == nil {
		s.Remotes = []RemoteMeta{}
	}
	return s, nil
}

// SaveSettings writes catalogs.json.
func SaveSettings(paths Paths, s Settings) error {
	if err := ensureDir(paths.ConfigDir); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := paths.SettingsFile + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, paths.SettingsFile)
}

// AnyEnabled reports whether at least one catalog source is enabled.
func (s Settings) AnyEnabled() bool {
	if s.OfficialEnabled || s.PersonalEnabled {
		return true
	}
	for _, r := range s.Remotes {
		if r.Enabled {
			return true
		}
	}
	return false
}

func remoteDir(paths Paths, id string) string {
	return filepath.Join(paths.RemoteRoot, sanitizeID(id))
}
