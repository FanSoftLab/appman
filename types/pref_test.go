// Package types provides tests for the preferences/options data structures.
package types

import (
	"testing"
)

func TestOptionsStructure(t *testing.T) {
	opts := Options{
		Name:              "test-app",
		From:              "https://example.com/app.AppImage",
		Executable:        "test",
		Force:             true,
		SelectDefault:     true,
		Integrate:         true,
		DoNotFilter:       false,
		FromGithub:        false,
		Silent:            false,
		UseAppImageUpdate: true,
		NoAppImageUpdate:  false,
		ForceRemove:       true,
		AllowPrerelease:   true,
	}

	if opts.Name != "test-app" {
		t.Errorf("Name = %q, want %q", opts.Name, "test-app")
	}
	if !opts.Force {
		t.Error("Force should be true")
	}
	if !opts.UseAppImageUpdate {
		t.Error("UseAppImageUpdate should be true")
	}
	if opts.NoAppImageUpdate {
		t.Error("NoAppImageUpdate should be false")
	}
}

func TestOptionsZeroValues(t *testing.T) {
	var opts Options

	if opts.Name != "" {
		t.Errorf("Name zero value = %q, want empty", opts.Name)
	}
	if opts.Force {
		t.Error("Force zero value should be false")
	}
	if opts.Integrate {
		t.Error("Integrate zero value should be false")
	}
}

func TestInstallOptionsStructure(t *testing.T) {
	opts := InstallOptions{
		Name:                   "test-app",
		Executable:             "test",
		From:                   "https://example.com/app.AppImage",
		FromGithub:             false,
		RemovePreviousVersions: true,
		DoNotFilter:            false,
		Silent:                 false,
		UpdateInplace:          true,
		SelectFirst:            true,
		Version:                "1.0.0",
		UpdatedAt:              "2024-01-01T00:00:00Z",
		ForceIntegrate:         true,
		SkipIntegrate:          false,
	}

	if opts.Name != "test-app" {
		t.Errorf("Name = %q, want %q", opts.Name, "test-app")
	}
	if !opts.RemovePreviousVersions {
		t.Error("RemovePreviousVersions should be true")
	}
	if !opts.UpdateInplace {
		t.Error("UpdateInplace should be true")
	}
	if !opts.SelectFirst {
		t.Error("SelectFirst should be true")
	}
	if opts.Version != "1.0.0" {
		t.Errorf("Version = %q, want %q", opts.Version, "1.0.0")
	}
	if opts.ForceIntegrate && opts.SkipIntegrate {
		t.Error("ForceIntegrate and SkipIntegrate should not both be true")
	}
}

func TestInstallOptionsZeroValues(t *testing.T) {
	var opts InstallOptions

	if opts.Name != "" {
		t.Errorf("Name zero value = %q, want empty", opts.Name)
	}
	if opts.RemovePreviousVersions {
		t.Error("RemovePreviousVersions zero value should be false")
	}
	if opts.UpdateInplace {
		t.Error("UpdateInplace zero value should be false")
	}
	if opts.ForceIntegrate {
		t.Error("ForceIntegrate zero value should be false")
	}
	if opts.SkipIntegrate {
		t.Error("SkipIntegrate zero value should be false")
	}
}

func TestInstallResultStructure(t *testing.T) {
	result := InstallResult{
		Asset: AppmanDlAsset{
			Name:     "app.AppImage",
			Download: "https://example.com/app.AppImage",
			Size:     "100MB",
		},
		Version:   "1.0.0",
		UpdatedAt: "2024-01-01T00:00:00Z",
	}

	if result.Asset.Name != "app.AppImage" {
		t.Errorf("Asset.Name = %q, want %q", result.Asset.Name, "app.AppImage")
	}
	if result.Version != "1.0.0" {
		t.Errorf("Version = %q, want %q", result.Version, "1.0.0")
	}
	if result.UpdatedAt != "2024-01-01T00:00:00Z" {
		t.Errorf("UpdatedAt = %q, want %q", result.UpdatedAt, "2024-01-01T00:00:00Z")
	}
}

func TestRemoveOptionsStructure(t *testing.T) {
	opts := RemoveOptions{
		Executable:    "test",
		NewFilepath:   "/new/path/app.AppImage",
		RemoveInPlace: true,
	}

	if opts.Executable != "test" {
		t.Errorf("Executable = %q, want %q", opts.Executable, "test")
	}
	if opts.NewFilepath != "/new/path/app.AppImage" {
		t.Errorf("NewFilepath = %q, want %q", opts.NewFilepath, "/new/path/app.AppImage")
	}
	if !opts.RemoveInPlace {
		t.Error("RemoveInPlace should be true")
	}
}

func TestRemoveOptionsZeroValues(t *testing.T) {
	var opts RemoveOptions

	if opts.Executable != "" {
		t.Errorf("Executable zero value = %q, want empty", opts.Executable)
	}
	if opts.NewFilepath != "" {
		t.Errorf("NewFilepath zero value = %q, want empty", opts.NewFilepath)
	}
	if opts.RemoveInPlace {
		t.Error("RemoveInPlace zero value should be false")
	}
}
