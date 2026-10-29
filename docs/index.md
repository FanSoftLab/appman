# Appman Documentation

## Overview
Appman is a command-line package manager for AppImages on Linux. It installs, updates, and manages AppImage applications from multiple sources.

## Quick Navigation

### Get Started
- [Installation](getting-started/installation.md) — Install appman (automated, manual, from source)
- [Quick Start](getting-started/quick-start.md) — First 5 minutes: config, install, update
- [Configuration](getting-started/configuration.md) — Initial setup and config file

### Core Tasks
- [Install AppImages](tasks/install-appimages.md) — From catalog, GitHub, URL, or local file
- [Update AppImages](tasks/update-appimages.md) — Single app or all apps
- [Search Catalog](tasks/search-catalog.md) — Interactive and non-interactive
- [Manage Catalogs](tasks/manage-catalogs.md) — Enable/disable, add remotes
- [Personal Catalog](tasks/personal-catalog.md) — Your local GitHub app list
- [Export and Import](tasks/export-import.md) — Backup, restore, migrate
- [Daemon Setup](tasks/daemon-setup.md) — Automatic background updates
- [Repair Metadata](tasks/repair-metadata.md) — Fix broken update sources

### Concepts
- [Architecture](concepts/architecture.md) — System design and data flow
- [Catalogs](concepts/catalogs.md) — Catalog types, priority, resolution
- [Storage Layout](concepts/storage-layout.md) — File locations and structure
- [Versioning](concepts/versioning.md) — Appman and AppImage versions

### Reference
- [Commands](reference/commands.md) — All commands and flags
- [Configuration](reference/configuration.md) — Config keys and environment variables
- [Catalog Format](reference/catalog-format.md) — JSON schemas
- [Export Format](reference/export-format.md) — Export/import manifest
- [UI Style](reference/ui-style.md) — Terminal output conventions

### Troubleshooting
- [Common Issues](troubleshooting/common-issues.md) — Symptoms, causes, fixes
- [Update Failures](troubleshooting/update-failures.md) — Update-specific problems
- [Integration Issues](troubleshooting/integration-issues.md) — Desktop integration
- [Daemon Issues](troubleshooting/daemon-issues.md) — Background update problems

### Contributing
- [Development](contributing/development.md) — Build, test, debug, release
- [Release Process](contributing/release-process.md) — Versioning and publishing

## External Resources
- [Upstream Zap](https://github.com/srevinsaju/zap)
- [AppImage Specification](https://docs.appimage.org/)
- [GitHub Releases](https://github.com/nikolya/appman/releases)
- [Issue Tracker](https://github.com/nikolya/appman/issues)

## License
MIT License — see [LICENSE](../LICENSE).