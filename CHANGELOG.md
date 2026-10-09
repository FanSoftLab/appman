# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **Application catalogs**: official (AppImage index), personal (local), and remote (URL / GitHub / file)
  - `appman catalog list|enable|disable|add|remove|update|edit|move|priority|import`
  - `appman catalog personal …` and `appman catalog apps …` (add / remove / edit entries)
  - Personal entry fields: summary, categories, homepage, maintainer, notes, version, slug
- **Export / import** of installed apps (`appman export` / `appman import`, pinned or `--latest`)
- **`appman info`** and **`appman history`** (per-app and global)
- Interactive **search** UI with preview panel, category filter, install from results
- JSON configuration (`~/.config/appman/config.json`)
- [`LICENSES.md`](./LICENSES.md) — third-party library attributions
- Safer GitHub install when a release has no `.AppImage` assets (no panic)
- Update/upgrade safety: soft-fail desktop extraction; progress-bar newlines; GitHub API timeouts

### Changed
- Main config format: **INI → JSON** (no automatic migration from `config.ini`)
- `update <appname>` updates a single app; `upgrade` updates all
- Config path: `~/.config/appman/` (no `v2` suffix)
- Default data directory: `~/.local/applications`

### Fixed
- Empty asset list panic after choosing a GitHub release without AppImages
- Config key normalization (`AppImageSuffix` / `appimage_suffix`)
- Treating `--github` as a download URL when flags are mis-ordered
- Various search UI and install-from-search issues

## [v2-continuous] - 2024-01-15

### Added
- Continuous release builds via GitHub Actions
- AppImage delta updates using appimage-update
- Interactive fuzzy search for AppImage catalog
- Systemd user service for automatic updates (appmand)
- Support for custom icon themes
- Desktop integration with xdg-desktop-menu

### Changed
- Migrated from Python (v1) to Go implementation
- AppImage index stored as JSON per application

### Fixed
- Handling of AppImages without embedded update information
- Symlink conflicts in ~/.local/bin
- Architecture filtering for asset selection
