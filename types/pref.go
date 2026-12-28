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
	UseAppImageUpdate bool // force AppImageUpdate/zsync when true
	NoAppImageUpdate  bool // skip zsync even if .upd_info exists
	ForceRemove       bool
	AllowPrerelease   bool // include GitHub prereleases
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
	// Version and UpdatedAt are optional; used when the asset is already known
	// (e.g. during fallback updates) so the index is written with correct metadata.
	Version   string
	UpdatedAt string
	// SHA256 and SHA1 are the expected checksums of a direct download, in hex.
	SHA256 string
	SHA1   string
	// ForceIntegrate: create desktop entries without prompting.
	// SkipIntegrate: do not create desktop entries and do not prompt.
	// When both are false, config.Integrate (yes/no/ask) applies.
	ForceIntegrate bool
	SkipIntegrate  bool
}

// InstallResult holds the result of an AppImage installation including the asset and version metadata.
type InstallResult struct {
	Asset     AppmanDlAsset
	Version   string
	UpdatedAt string
}

// ToRemoveOptions converts InstallOptions to RemoveOptions.
func (options InstallOptions) ToRemoveOptions() RemoveOptions {
	return RemoveOptions{Executable: options.Executable}
}

// RemoveOptions holds the options for removing an AppImage.
type RemoveOptions struct {
	Executable string
	// Silent suppresses user-facing removal messages (e.g. during upgrade).
	Silent bool
	// Yes skips all confirmation prompts (non-interactive mode).
	Yes bool

	// optional for inplace updates
	NewFilepath   string
	RemoveInPlace bool
}
