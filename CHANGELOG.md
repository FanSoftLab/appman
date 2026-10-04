# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.4.0] - 2026-10-04

### Added
- Application catalog management system (`appman catalog` command)
  - Official, personal, and remote catalog support
  - Catalog enable/disable, priority ordering
  - Remote catalog add/remove/update/edit/move
  - Personal catalog apps management (add/remove/edit/clear/export)
  - Catalog import from URL, GitHub repo, or local file

### Changed
- Enhanced catalog documentation and CLI help text

## [v0.3.0] - 2026-09-27

### Added
- Export/import functionality for installed AppImages
  - `appman export` — JSON manifest with versions and sources
  - `appman import` — Restore with pinned or latest versions
  - `--reinstall`, `--latest`, `--yes`, `--silent` flags

- Update safety improvements
  - `--dry-run` / `--check` for `appman upgrade` (no download)
  - Old install preserved until new binary verified (ELF check)
  - Missing `.desktop` files no longer remove app
  - Asset selection prefers same app name / previous asset
  - `--force-remove` restores index metadata on failure

- GitHub release fetching reliability and performance improvements
  - Fast `GetLatestRelease` path with network timeout
  - Large repos (e.g. FreeCAD) no longer hang

### Changed
- Improved install flexibility with multiple sources (catalog, GitHub, URL, local)
- Enhanced CLI UX and error messages

## [v0.2.0] - 2026-09-20

### Added
- High-performance fuzzy search engine
  - BM25 scoring with MMR diversification
  - Query expansion and Cyrillic support
  - Interactive finder with preview

- Search engine upgrades
  - Improved precision and unicode support
  - N-gram indexing and query expansion
  - Category filtering (`-c` flag)
  - List categories (`--list-categories`)

### Changed
- Enhanced AppImage management core functionality
- Improved CLI user experience and system integration

## [v0.1.0] - 2026-09-15

### Added
- Initial project structure and core implementation
- AppImage installation from catalog, GitHub releases, direct URLs, local files
- Desktop integration (icons, .desktop files, symlinks)
- Update via AppImageUpdate (zsync) and source channels
- Daemon (`appmand`) for automatic updates with systemd integration
- Search, list, remove, info, history commands
- Configuration management (`appman config`, `appman init`)
- Repair command for fixing install metadata
- Multi-architecture support (amd64, 386, arm, arm64)
- Cross-compilation via Docker build script

### Changed
- Renamed project from Zap to Appman
- Updated all documentation and branding
- Centralized file permissions handling
- Cleaned up variable declarations

---

## Version History

| Version | Date | Description |
|---------|------|-------------|
| v0.4.0 | 2026-10-04 | Catalog management system |
| v0.3.0 | 2026-09-27 | Export/import, update safety, GitHub fetch fixes |
| v0.2.0 | 2026-09-20 | Fuzzy search engine, search improvements |
| v0.1.0 | 2026-09-15 | Initial release (fork of Zap) |

---

## Upstream

This project is a fork of [Zap](https://github.com/srevinsaju/zap) by Srevin Saju.
The original project's history is preserved in the fork's git history.
See [README.md](./README.md#license--attribution) for license and attribution details.