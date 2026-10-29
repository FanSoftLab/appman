# Configuration Reference

## Configuration File
Location: `~/.config/appman/config.json`

## Settings

| Setting | Default | Description |
|---------|---------|-------------|
| `LocalStore` | `~/.local/share/appman/v2` | AppImage storage directory |
| `IconStore` | `~/.local/share/appman/v2/icons` | Icon storage directory |
| `IndexStore` | `~/.local/share/appman/v2/index` | Per-app metadata index directory |
| `ApplicationStore` | `~/.local/share/applications` | Desktop entry directory |
| `Mirror` | `https://g.srev.in/get-appimage/%s/core.json` | Catalog URL template (`%s` = app name) |
| `MirrorRoot` | `https://g.srev.in/get-appimage` | Catalog base URL |
| `Integrate` | `ask` | Desktop integration: `yes`, `no`, `ask` |
| `CustomIconTheme` | `false` | Use system icon theme instead of bundled |
| `AppImageSuffix` | `""` | Suffix shown next to app name in menus |
| `GitHubToken` | `""` | GitHub API token (masked in output) |

## Integrate Values
| Value | Behavior |
|-------|----------|
| `yes` | Always create desktop entries and symlinks |
| `no` | Never integrate |
| `ask` | Prompt on each install (default) |

## Environment Variables
Environment variables override config file settings.

| Variable | Overrides | Description |
|----------|-----------|-------------|
| `APPMAN_CONFIG_DIR` | Config directory | Default: `~/.config/appman` |
| `APPMAN_DATA_DIR` | Data directory | Default: `~/.local/share/appman/v2` |
| `APPMAN_MIRROR` | `Mirror` | Catalog URL template |
| `APPMAN_MIRROR_ROOT` | `MirrorRoot` | Catalog base URL |
| `DEBUG` | Logging level | Enable debug logging |
| `GITHUB_TOKEN` | `GitHubToken` | GitHub API token (also `GH_TOKEN`, `APPMAN_GITHUB_TOKEN`) |

Priority: environment > config file.

## GitHub Token
Required for:
- `appman catalog personal refresh` (avoids ~60 req/hour limit)
- GitHub installs/updates (higher rate limit)

### Set via Config (persisted)
```bash
appman config --set github_token=ghp_your_token_here
```

### Set via Environment (overrides config)
```bash
export GITHUB_TOKEN=ghp_your_token_here
```

Create a classic token with `public_repo` scope, or fine-grained read access to public repositories.

## Path Expansion
All path values support tilde (`~`) expansion to home directory.

## Examples

### Custom Data Directory
```bash
appman config --set localstore=/mnt/storage/appman
appman config --set iconstore=/mnt/storage/appman/icons
appman config --set indexstore=/mnt/storage/appman/index
```

### Always Integrate
```bash
appman config --set integrate=yes
```

### Never Integrate
```bash
appman config --set integrate=no
```

### Custom Catalog Mirror
```bash
appman config --set mirror=https://my-mirror.example.com/get-appimage/%s/core.json
appman config --set mirrorroot=https://my-mirror.example.com/get-appimage
```

### View Current Configuration
```bash
appman config --show
```

## Verification
```bash
appman config --show
```
Confirms all values are set correctly.