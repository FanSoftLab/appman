# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Comprehensive Go documentation for all packages
- CONTRIBUTING.md with development setup guide
- llms.txt for AI-assisted development

### Changed
- Improved README.md structure with badges and organized sections

### Fixed
- Various documentation gaps in exported functions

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
- Configuration now uses INI format in XDG config directory
- AppImage index stored as JSON per application

### Fixed
- Handling of AppImages without embedded update information
- Symlink conflicts in ~/.local/bin
- Architecture filtering for asset selection

## [v1.0.0] - 2020-06-01

### Added
- Initial Python implementation (as Zap)
- Basic AppImage installation from AppImage catalog
- GitHub releases support
- Local AppImage file installation
- Desktop integration
- Configuration via interactive wizard

---

For older changes, see the [GitHub Releases](https://github.com/nikolya/appman/releases) page.