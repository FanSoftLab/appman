package catalog

import (
	"encoding/json"
	"os"
	"path/filepath"

	"appman/internal/helpers"
)

// LoadSettings reads catalogs.json or returns defaults.
func LoadSettings(paths Paths) (Settings, error) {
	data, err := os.ReadFile(paths.SettingsFile)
	if err != nil {
		if os.IsNotExist(err) {
			if s, ok := migrateLegacySettings(paths); ok {
				return s, nil
			}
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
	return helpers.WriteFileAtomic(paths.SettingsFile, data, 0o644)
}

// migrateLegacySettings moves settings from the old location. The file name is
// generic, so a file without appman's keys is left alone.
func migrateLegacySettings(paths Paths) (Settings, bool) {
	if paths.LegacySettingsFile == "" {
		return Settings{}, false
	}
	data, err := os.ReadFile(paths.LegacySettingsFile)
	if err != nil {
		return Settings{}, false
	}
	var keys map[string]json.RawMessage
	if json.Unmarshal(data, &keys) != nil || keys["official_enabled"] == nil || keys["personal_enabled"] == nil {
		return Settings{}, false
	}
	var s Settings
	if json.Unmarshal(data, &s) != nil {
		return Settings{}, false
	}
	if s.Remotes == nil {
		s.Remotes = []RemoteMeta{}
	}
	if SaveSettings(paths, s) == nil {
		_ = os.Remove(paths.LegacySettingsFile)
	}
	return s, true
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
