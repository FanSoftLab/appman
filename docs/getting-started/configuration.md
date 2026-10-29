# Configuration

## Configuration File
Location: `~/.config/appman/config.json`

Run interactive wizard:
```bash
appman config
```

## Settings Reference

| Key | Default | Description |
|-----|---------|-------------|
| `LocalStore` | `~/.local/share/appman/v2` | AppImage storage directory |
| `IconStore` | `~/.local/share/appman/v2/icons` | Icon storage directory |
| `IndexStore` | `~/.local/share/appman/v2/index` | Per-app metadata directory |
| `ApplicationStore` | `~/.local/share/applications` | Desktop entry directory |
| `Mirror` | `https://g.srev.in/get-appimage/%s/core.json` | Catalog URL template (`%s` = app name) |
| `MirrorRoot` | `https://g.srev.in/get-appimage` | Catalog base URL |
| `Integrate` | `ask` | Desktop integration: `yes`, `no`, `ask` |
| `CustomIconTheme` | `false` | Use system icon theme instead of bundled |
| `AppImageSuffix` | `""` | Suffix shown next to app name in menus |
| `GitHubToken` | `""` | GitHub API token (masked in output) |

## Change a Setting
```bash
appman config --set localstore=/opt/appimages
appman config --set integrate=yes
appman config --set customicontheme=true
```

## View Current Configuration
```bash
appman config --show
```

## Reset to Defaults
```bash
appman config --reset
```

## Environment Variable Overrides
| Variable | Overrides |
|----------|-----------|
| `APPMAN_CONFIG_DIR` | Config directory (`~/.config/appman`) |
| `APPMAN_DATA_DIR` | Data directory (`~/.local/share/appman/v2`) |
| `APPMAN_MIRROR` | Catalog mirror template |
| `APPMAN_MIRROR_ROOT` | Catalog mirror root |
| `DEBUG` | Enable debug logging |
| `GITHUB_TOKEN` | GitHub token (also `GH_TOKEN`, `APPMAN_GITHUB_TOKEN`) |

Priority: environment > config file.

## GitHub Token
Required for:
- `appman catalog personal refresh` (avoids rate limit)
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
All path values support tilde (`~`) expansion.

## Examples

### Custom Data Directory
```bash
appman config --set localstore=/mnt/storage/appman
appman config --set iconstore=/mnt/storage/appman/icons
appman config --set indexstore=/mnt/storage/appman/index
```

### Always Integrate (No Prompt)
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

## Verification
```bash
appman config --show
```
Confirms all values are set correctly.