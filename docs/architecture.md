# Appman Architecture

## Overview

Appman is a command-line package manager for AppImages on Linux. It follows a modular Go package structure with clear separation of concerns.

## Package Structure

```
appman/
├── main.go              # CLI entry point, command definitions (urfave/cli v2)
├── cli.go               # CLI command handlers and wrappers
├── config/              # Configuration management
├── appimage/            # Core AppImage operations (install, update, remove, list)
├── daemon/              # Background update daemon (appmand)
├── index/               # Release index fetching (Appman catalog, GitHub)
├── search/              # Interactive fuzzy search engine
├── catalog/             # Application catalog management
├── types/               # Shared data structures
├── internal/helpers/    # Internal utilities
├── logging/             # Centralized logging
├── tui/                 # Terminal UI utilities (tables, progress bars)
├── exceptions/          # Sentinel errors
└── assets/              # Static assets
```

## Core Packages

### config
- **config.go** - Configuration struct, loading, validation, defaults
- **init.go** - Interactive configuration wizard (`appman init`)
- **path.go** - Config file path resolution (`~/.config/appman/config.json`)
- **config_example_test.go** - Example tests

Key settings:
- `LocalStore` - AppImage storage directory (`~/.local/share/appman/v2`)
- `IconStore` - Icon storage (`~/.local/share/appman/v2/icons`)
- `IndexStore` - Per-app JSON index files (`~/.local/share/appman/v2/index`)
- `ApplicationStore` - Desktop files (`~/.local/share/applications`)
- `Mirror` / `MirrorRoot` - Catalog URLs
- `Integrate` - Desktop integration mode (yes/no/ask)
- `CustomIconTheme` - Use system icon theme

### appimage
- **appimage.go** - Main entry points: Install, Update, Remove, List, Upgrade, Repair, Info, History
- **types.go** - Core types: AppImage, Source, UpdateHistoryEntry, InstallOptions, UpdateOptions
- **release.go** - Release metadata handling, version comparison
- **setup.go** - Desktop integration (icons, .desktop files, symlinks)
- **utils.go** - Shared utilities

Operations:
- **Install** - Downloads AppImage, extracts icon, creates desktop entry, symlinks to `~/.local/bin`
- **Update** - Uses AppImageUpdate (zsync) when available, falls back to source (GitHub/catalog)
- **Remove** - Cleans up AppImage, icon, desktop file, index, symlink
- **Upgrade** - Bulk update all installed apps (non-interactive)
- **Repair** - Fixes source metadata for automatic updates

### index
- **appman.go** - Appman catalog index fetching and parsing
- **github.go** - GitHub Releases API interaction
- **init.go** - Index initialization and caching

Catalog sources:
- **Official** - Community AppImage index (appimage.github.io / g.srev.in)
- **GitHub** - Direct GitHub Releases with AppImage assets

### search
- **engine/** - High-performance fuzzy search engine
  - BM25 scoring with MMR diversification
  - N-gram indexing, query expansion
  - Cyrillic support, category filtering
- **search.go** - CLI integration
- **cli.go** - Search command options

### catalog
- **manager.go** - Catalog manager (enable/disable, status, priority)
- **settings.go** - Catalog settings persistence
- **personal.go** - Personal catalog (local GitHub apps)
- **remote.go** - Remote catalogs (HTTP, GitHub, local file)
- **local_apps.go** - Apps in local catalogs
- **resolve.go** - App resolution across catalogs
- **types.go** - Catalog types (Entry, Source, Settings)
- **paths.go** - Catalog file paths
- **count.go** - Official app counting

Catalog hierarchy (priority):
1. Personal (highest)
2. Remotes (ordered by priority)
3. Official (lowest, if enabled)

### daemon
- **main.go** - Daemon entry point, update sync logic
- **systemd.go** - Systemd user service installation
- **helpers.go** - Daemon utilities

Runs periodic update checks via systemd user timer.

### types
- **types.go** - InstallOptions, UpdateOptions, RemoveOptions
- **pref.go** - Preferences and configuration types
- **appman.go** - Appman-specific types

### internal/helpers
- **cli.go** - CLI helpers (survey prompts)
- **version.go** - Version formatting
- **fileutils.go** - File operations
- **net.go** - HTTP utilities
- **timefmt.go** - Time formatting
- **arch.go** - Architecture detection
- **release.go** - Release helpers
- **assets.go** - Asset selection logic

### logging
- **init.go** - Centralized logger (withmandala/go-log)

### tui
- **table.go** - Table rendering
- **progressbar.go** - Progress bars for downloads
- **constants.go** - Color constants
- **tui.go** - Help templates, UI utilities

### exceptions
- **errors.go** - Sentinel errors (ErrInterrupt, ErrUserAborted, ErrGitHubFromFlagMissing, etc.)

## Data Flow

```
User Command
     │
     ▼
main.go (urfave/cli) → Command Handler (cli.go)
     │
     ├─► config.Load() → Config struct
     │
     ├─► appimage.Install/Update/Remove/... (core operations)
     │       │
     │       ├─► index.Fetch() → Release metadata (catalog/GitHub)
     │       │
     │       ├─► download.AppImage() → LocalStore
     │       │
     │       ├─► setup.DesktopIntegration() → Icons, .desktop, symlinks
     │       │
     │       └─► index.Save() → IndexStore (per-app JSON)
     │
     ├─► catalog.Manager → Catalog operations
     │
     ├─► search.Engine → Fuzzy search
     │
     └─► daemon.Sync → Background updates
```

## Storage Layout

```
~/.local/share/appman/v2/
├── <appname>/
│   ├── <appname>.AppImage          # The AppImage binary
│   ├── <appname>.png               # Extracted icon
│   └── <appname>.json              # Index metadata (version, source, history)
├── icons/                          # Icon cache
└── index/                          # Legacy index (being phased out)

~/.config/appman/
├── config.json                     # Main configuration
└── catalogs.json                   # Catalog settings (enabled, remotes, personal)

~/.local/share/applications/
└── appman-<appname>.desktop        # Desktop entries

~/.local/bin/
└── <appname> → ~/.local/share/appman/v2/<appname>/<appname>.AppImage  # Symlink
```

## Key Design Decisions

1. **Single binary** - No runtime dependencies except FUSE and xdg-utils
2. **Per-app index files** - Each app has its own JSON metadata for atomic updates
3. **Source tracking** - Every install records source (catalog/GitHub/URL) for correct updates
4. **Non-interactive by default** - Flags like `--silent --select-first` for automation
5. **Safety first** - Old binary preserved until new one verified; metadata restored on failure
6. **Catalog as optional** - Direct install (`--github`, `--from URL`) works without catalogs

## External Dependencies

| Package | Purpose |
|---------|---------|
| `urfave/cli/v2` | CLI framework |
| `survey/v2` | Interactive prompts |
| `go-github/v31` | GitHub API |
| `appimage-update` | zsync delta updates |
| `beeep` | Desktop notifications |
| `progressbar/v3` | Download progress |
| `go-log` | Structured logging |
| `xdg` | XDG directory spec |
| `ini.v1` | Config file parsing (legacy) |

## Build & Versioning

- Version embedded at build time via `-ldflags`:
  - `main.BuildVersion` - Git tag or commit
  - `main.BuildTime` - UTC timestamp
  - `main.BuildSource` - Commit hash or "github"
- Docker multi-arch build via `build.sh` + `Dockerfile.build`
- Cross-compilation: `GOOS=linux GOARCH=arm64 go build`

## Testing

- Unit tests: `*_test.go` files alongside packages
- Table-driven tests for core logic
- Example tests for documentation
- Run: `go test ./...` or `make test`