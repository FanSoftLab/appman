// Package types defines the core data structures used across the appman application.
// It contains configuration options, installation parameters, release metadata,
// and asset information structures that are shared between packages.
package types

// Options holds the common options for AppImage operations.
type Options struct {
	Name              string
	From              string
	Executable        string
	Force             bool
	SelectDefault     bool
	Integrate         bool
	DoNotFilter       bool
	FromGithub        bool
	Silent            bool
	UseAppImageUpdate bool
	ForceRemove       bool
}

// InstallOptions holds the options for installing an AppImage.
type InstallOptions struct {
	Name                   string
	Executable             string
	From                   string
	FromGithub             bool
	RemovePreviousVersions bool
	DoNotFilter            bool
	Silent                 bool
	UpdateInplace          bool
	SelectFirst            bool
}

// InstallResult holds the result of an AppImage installation including the asset and version metadata.
type InstallResult struct {
	Asset      AppmanDlAsset
	Version    string
	UpdatedAt  string
}

// ToRemoveOptions converts InstallOptions to RemoveOptions.
func (options InstallOptions) ToRemoveOptions() RemoveOptions {
	return RemoveOptions{Executable: options.Executable}
}

// RemoveOptions holds the options for removing an AppImage.
type RemoveOptions struct {
	Executable string

	// optional for inplace updates
	NewFilepath   string
	RemoveInPlace bool
}
