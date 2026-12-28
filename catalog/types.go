// Package catalog manages official, personal, and remote application catalogs for appman.
package catalog

import "time"

const (
	FormatName = "appman-catalog"
	FormatVer  = 1

	IDOfficial = "official"
	IDPersonal = "personal"
)

// Source describes how to install an app from a catalog entry.
type Source struct {
	Type string `json:"type"`           // github | url | catalog
	Slug string `json:"slug,omitempty"` // owner/repo for github
	URL  string `json:"url,omitempty"`  // direct download URL
	// SHA256 is the checksum of the file behind URL, in hex.
	SHA256 string `json:"sha256,omitempty"`
}

// Entry is one application in a catalog.
type Entry struct {
	ID         string   `json:"id"`
	Name       string   `json:"name,omitempty"`
	Summary    string   `json:"summary,omitempty"` // short description
	Categories []string `json:"categories,omitempty"`
	Homepage   string   `json:"homepage,omitempty"`
	Maintainer string   `json:"maintainer,omitempty"`
	Notes      string   `json:"notes,omitempty"` // free-form notes
	Source     Source   `json:"source"`
	Executable string   `json:"executable,omitempty"`
	Integrated bool     `json:"integrated,omitempty"`
	Version    string   `json:"version,omitempty"`
}

// Document is the on-disk / remote catalog JSON format.
type Document struct {
	Format      string  `json:"format"`
	Version     int     `json:"version"`
	Name        string  `json:"name,omitempty"`
	Description string  `json:"description,omitempty"`
	UpdatedAt   string  `json:"updated_at,omitempty"`
	Apps        []Entry `json:"apps"`
}

// RemoteMeta is stored per remote catalog.
type RemoteMeta struct {
	ID         string `json:"id"`
	Name       string `json:"name,omitempty"`
	Origin     string `json:"origin"`
	Enabled    bool   `json:"enabled"`
	ImportedAt string `json:"imported_at,omitempty"`
}

// Settings is catalogs.json in config dir.
type Settings struct {
	OfficialEnabled bool         `json:"official_enabled"`
	PersonalEnabled bool         `json:"personal_enabled"`
	Remotes         []RemoteMeta `json:"remotes"`
}

// DefaultSettings returns defaults (official + personal on).
func DefaultSettings() Settings {
	return Settings{
		OfficialEnabled: true,
		PersonalEnabled: true,
		Remotes:         []RemoteMeta{},
	}
}

// EmptyDocument returns an empty personal catalog shell.
func EmptyDocument(name string) Document {
	return Document{
		Format:    FormatName,
		Version:   FormatVer,
		Name:      name,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		Apps:      []Entry{},
	}
}
