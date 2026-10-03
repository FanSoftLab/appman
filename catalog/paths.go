package catalog

import (
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
)

// Paths holds filesystem locations for catalog data.
type Paths struct {
	ConfigDir    string // ~/.config/appman
	SettingsFile string // catalogs.json
	DataRoot     string // catalogs under LocalStore (or XDG data if empty)
	PersonalDir  string
	PersonalFile string
	RemoteRoot   string
}

// ResolvePaths builds paths from optional localStore root (AppImage data dir).
func ResolvePaths(localStore string) (Paths, error) {
	configDir, err := xdg.ConfigFile("appman")
	if err != nil {
		return Paths{}, err
	}
	// xdg.ConfigFile returns a file path candidate; we need the directory
	configDir = filepath.Dir(configDir)

	dataRoot := filepath.Join(localStore, "catalogs")
	if localStore == "" {
		data, err := xdg.DataFile("appman/catalogs/.keep")
		if err != nil {
			return Paths{}, err
		}
		dataRoot = filepath.Dir(data)
	}

	personalDir := filepath.Join(dataRoot, "personal")
	p := Paths{
		ConfigDir:    configDir,
		SettingsFile: filepath.Join(configDir, "catalogs.json"),
		DataRoot:     dataRoot,
		PersonalDir:  personalDir,
		PersonalFile: filepath.Join(personalDir, "catalog.json"),
		RemoteRoot:   filepath.Join(dataRoot, "remote"),
	}
	return p, nil
}

func ensureDir(path string) error {
	return os.MkdirAll(path, 0o750)
}
