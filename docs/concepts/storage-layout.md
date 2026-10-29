# Storage Layout

## Overview
Appman stores data in standard XDG directories. All paths are configurable via `appman config`.

## Directory Structure

### Data Directory (Default: `~/.local/share/appman/v2/`)
```
~/.local/share/appman/v2/
├── <appname>/
│   ├── <appname>.AppImage          # AppImage binary
│   ├── <appname>.png               # Extracted icon
│   └── <appname>.json              # Per-app metadata (version, source, history)
├── icons/                          # Icon cache (shared)
└── index/                          # Legacy index (being phased out)
```

**Per-app directory (`<appname>/`):**
- Named by executable name (unique identifier)
- Contains all files for one application
- Atomic updates: new files written, then swapped

**Per-app metadata (`<appname>.json`):**
```json
{
  "executable": "firefox",
  "version": "120.0",
  "size": "85M",
  "installed_at": "2026-01-15T10:30:00Z",
  "updated_at": "2026-10-01T14:22:00Z",
  "integrated": true,
  "source": {
    "identifier": "appimage.index",
    "meta": {
      "slug": "firefox",
      "url": "",
      "crawled_on": "2026-10-01T14:22:00Z"
    }
  },
  "update_history": [
    {
      "version": "119.0",
      "updated_at": "2026-09-15T10:30:00Z",
      "size": "84M",
      "action": "update"
    }
  ]
}
```

### Configuration Directory (`~/.config/appman/`)
```
~/.config/appman/
├── config.json                     # Main configuration
└── catalogs.json                   # Catalog settings (enabled, remotes, personal)
```

**config.json:**
```json
{
  "LocalStore": "~/.local/share/appman/v2",
  "IconStore": "~/.local/share/appman/v2/icons",
  "IndexStore": "~/.local/share/appman/v2/index",
  "ApplicationStore": "~/.local/share/applications",
  "Mirror": "https://g.srev.in/get-appimage/%s/core.json",
  "MirrorRoot": "https://g.srev.in/get-appimage",
  "Integrate": "ask",
  "CustomIconTheme": false,
  "AppImageSuffix": "",
  "GitHubToken": ""
}
```

**catalogs.json:**
```json
{
  "personal": { "enabled": true, "apps": { ... } },
  "official": { "enabled": true },
  "remotes": [
    { "id": "my-cat", "name": "My Catalog", "origin": "https://...", "enabled": true, "priority": 1 }
  ]
}
```

### Desktop Entries (`~/.local/share/applications/`)
```
~/.local/share/applications/
└── appman-<appname>.desktop        # Desktop entry for each integrated app
```

**Desktop entry example:**
```ini
[Desktop Entry]
Name=Firefox
Exec=/home/user/.local/share/appman/v2/firefox/firefox.AppImage
Icon=/home/user/.local/share/appman/v2/firefox/firefox.png
Type=Application
Categories=Network;WebBrowser;
StartupNotify=true
X-AppImage-Comment=Managed by appman
```

### Symlinks (`~/.local/bin/`)
```
~/.local/bin/
└── <appname> → ~/.local/share/appman/v2/<appname>/<appname>.AppImage
```
- Added to PATH for command-line execution
- Created during install with integration
- Removed during uninstall

## Configurable Paths
All paths can be changed via `appman config --set`:

| Setting | Default | Description |
|---------|---------|-------------|
| `LocalStore` | `~/.local/share/appman/v2` | AppImage storage |
| `IconStore` | `~/.local/share/appman/v2/icons` | Icon storage |
| `IndexStore` | `~/.local/share/appman/v2/index` | Metadata index |
| `ApplicationStore` | `~/.local/share/applications` | Desktop entries |

Environment variable overrides:
- `APPMAN_DATA_DIR` — overrides `LocalStore` (and derived IconStore/IndexStore)
- `APPMAN_CONFIG_DIR` — overrides config directory

## Path Expansion
All path values support tilde (`~`) expansion to home directory.

## Verification
```bash
# Show current paths
appman config --show

# Check data directory
ls -la ~/.local/share/appman/v2/

# Check config directory
ls -la ~/.config/appman/

# Check desktop entries
ls -la ~/.local/share/applications/appman-*.desktop

# Check symlinks
ls -la ~/.local/bin/
```

## Troubleshooting

| Issue | Cause | Fix |
|-------|-------|-----|
| Permission denied | Wrong ownership | `chown -R $USER:$USER ~/.local/share/appman ~/.config/appman` |
| AppImage not found | Data dir changed | Update `LocalStore` in config or set `APPMAN_DATA_DIR` |
| Desktop entry missing | Integration skipped | Re-run install with integration enabled |
| Symlink broken | AppImage moved/removed | Reinstall or repair |
| Config not found | Config dir changed | Set `APPMAN_CONFIG_DIR` or recreate config |

## Related
- [Configuration](../getting-started/configuration.md) — Change storage paths
- [Architecture](architecture.md) — Data flow overview