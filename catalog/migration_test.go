package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsAreInAppmanDir(t *testing.T) {
	paths, err := ResolvePaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(paths.ConfigDir) != "appman" || filepath.Dir(paths.SettingsFile) != paths.ConfigDir {
		t.Errorf("settings file = %s", paths.SettingsFile)
	}
}

func TestLegacySettingsMigration(t *testing.T) {
	paths := testPaths(t)
	paths.LegacySettingsFile = filepath.Join(t.TempDir(), "catalogs.json")
	legacy := `{"official_enabled":false,"personal_enabled":true,"remotes":[{"id":"r","origin":"/x.json","enabled":true}]}`
	if err := os.WriteFile(paths.LegacySettingsFile, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second read uses the new file
		s, err := LoadSettings(paths)
		if err != nil {
			t.Fatal(err)
		}
		if s.OfficialEnabled || !s.PersonalEnabled || len(s.Remotes) != 1 {
			t.Errorf("settings lost: %+v", s)
		}
	}
	if _, err := os.Stat(paths.LegacySettingsFile); !os.IsNotExist(err) {
		t.Error("old file must be moved")
	}
}

func TestForeignCatalogsFileIsKept(t *testing.T) {
	paths := testPaths(t)
	paths.LegacySettingsFile = filepath.Join(t.TempDir(), "catalogs.json")
	if err := os.WriteFile(paths.LegacySettingsFile, []byte(`{"other":"app"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, err := LoadSettings(paths); err != nil || !s.OfficialEnabled {
		t.Errorf("want defaults, got %+v, %v", s, err)
	}
	if _, err := os.Stat(paths.LegacySettingsFile); err != nil {
		t.Error("a file of another program was removed")
	}
}

func TestAddAppKeepsDamagedCatalog(t *testing.T) {
	paths := testPaths(t)
	if err := ensureDir(paths.PersonalDir); err != nil {
		t.Fatal(err)
	}
	const damaged = `{"apps": [ {"id": "precious"}, ]}`
	if err := os.WriteFile(paths.PersonalFile, []byte(damaged), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CatalogAddApp(paths, DefaultSettings(), IDPersonal, "o/r", "r"); err == nil {
		t.Error("expected an error")
	}
	if got, _ := os.ReadFile(paths.PersonalFile); string(got) != damaged {
		t.Errorf("catalog was overwritten: %s", got)
	}
}

func TestRemoteCannotTakeReservedID(t *testing.T) {
	meta, err := AddRemote(testPaths(t), testOrigin(t, "catalog.json"), "Personal", true)
	if err != nil {
		t.Fatal(err)
	}
	if meta.ID != "remote-personal" {
		t.Errorf("ID = %q", meta.ID)
	}
}
