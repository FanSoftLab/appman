# Commands Reference

Run `appman --help` or `appman <command> --help` for detailed usage.

## Global Flags
| Flag | Alias | Description |
|------|-------|-------------|
| `--help` | `-h` | Show help |
| `--version` | `-v` | Show version information |

---

## install
Install an AppImage from the catalog, GitHub, or a URL.

```bash
appman install [app-name] [flags]
```

### Flags
| Flag | Alias | Description |
|------|-------|-------------|
| `--from` | | GitHub slug, HTTPS URL, local path, or `file://` URI |
| `--github` | | Use `--from` as GitHub `owner/repo` |
| `--executable` | | Binary name in `~/.local/bin` (default: app name) |
| `--select-first` | | Auto-pick latest release / first matching asset |
| `--silent` | `-q`, `--no-interactive` | Non-interactive mode (no prompts) |
| `--no-filter` | | Show AppImages for all architectures |
| `--update` | `-u` | Allow reinstall if already installed |
| `--version` | | Specific version to install |
| `--no-integrate` | | Skip desktop integration |

### Examples
```bash
# From catalog
appman install firefox
appman install firefox --select-first --silent

# From GitHub
appman install --github --from usebruno/bruno bruno
appman install --github --from usebruno/bruno --select-first --silent

# From URL
appman install --from https://example.com/App.AppImage

# From local file
appman install --from ./App.AppImage
```

---

## update
Update a specific installed AppImage.

```bash
appman update <app-name> [flags]
```

### Flags
| Flag | Alias | Description |
|------|-------|-------------|
| `--executable` | | Executable name (unique identifier) |
| `--select-first` | | Auto-select first release/asset |
| `--with-au` | `--with-appimageupdate`, `--au` | Use the update information inside the AppImage first |
| `--no-au` | | Ignore the update information inside the AppImage |
| `--force` | | Reinstall even if version looks same |
| `--pre` | | Allow GitHub pre-releases |
| `--force-remove` | | Install like new: reset the source, history and install date |
| `--silent` | `-q`, `--no-interactive` | Non-interactive mode |
| `--no-filter` | | Show all architectures |

### Examples
```bash
appman update firefox
appman update firefox --silent
appman update firefox --force
appman update firefox --pre
appman update firefox --no-au
```

---

## upgrade
Update all installed AppImages (non-interactive).

```bash
appman upgrade [flags]
```

### Flags
| Flag | Alias | Description |
|------|-------|-------------|
| `--dry-run` | `--check`, `-n` | Only check for updates; do not download or install |

### Examples
```bash
appman upgrade
appman upgrade --dry-run
appman upgrade --check
```

---

## remove
Remove an installed AppImage.

```bash
appman remove <app-name> [flags]
```

### Flags
| Flag | Alias | Description |
|------|-------|-------------|
| `--yes` | `-y` | Skip confirmation prompts |
| `--silent` | `-q`, `--no-interactive` | Non-interactive mode |

### Examples
```bash
appman remove firefox
appman remove firefox --yes
appman remove firefox element zoom
```

---

## search
Search the AppImage catalog.

```bash
appman search [query] [flags]
```

### Flags
| Flag | Alias | Description |
|------|-------|-------------|
| `--name` | `-n` | Search query (same as positional argument) |
| `--category` | `-c` | Filter by category (comma-separated, OR) |
| `--list-categories` | | List all categories and exit |

### Examples
```bash
appman search                    # Interactive
appman search firefox            # Non-interactive
appman search -c Office          # Category filter
appman search -c Network vlc     # Category + query
appman search --list-categories  # List categories
```

---

## list
List installed AppImages.

```bash
appman list [flags]
```

### Flags
| Flag | Description |
|------|-------------|
| `--no-color` | Disable colored output |
| `--index` | Show full index paths |

### Examples
```bash
appman list
appman list --no-color
```

---

## export
Export installed AppImages to JSON manifest.

```bash
appman export [file] [flags]
```

### Flags
| Flag | Alias | Description |
|------|-------|-------------|
| `--output` | `-o` | Output file path (default: stdout) |

### Examples
```bash
appman export                    # stdout
appman export apps.json          # to file
appman export -o backup.json     # via --output
```

---

## import
Install AppImages from export manifest.

```bash
appman import <file> [flags]
```

### Flags
| Flag | Alias | Description |
|------|-------|-------------|
| `--latest` | `-l` | Install newest releases (ignore manifest versions) |
| `--yes` | `-y` | Skip confirmation prompt |
| `--reinstall` | | Reinstall even if already present |
| `--silent` | `-q` | Reduce interactive prompts |

### Examples
```bash
appman import apps.json                    # pinned versions
appman import apps.json --latest           # latest versions
appman import apps.json --latest --yes     # non-interactive
appman import apps.json --reinstall        # force reinstall
```

---

## info
Show detailed information about an installed AppImage.

```bash
appman info <app-name>
```

### Examples
```bash
appman info firefox
```

---

## history
Show install/update history.

```bash
appman history [app-name]
```

### Aliases
- `hist`

### Examples
```bash
appman history              # all apps
appman history firefox      # one app
appman hist firefox         # alias
```

---

## repair
Fix install metadata for automatic updates.

```bash
appman repair [app-name] [flags]
```

### Flags
| Flag | Description |
|------|-------------|
| `--github` | Set source to GitHub (requires `--from owner/repo`) |
| `--from` | GitHub `owner/repo` or catalog name to store as source |

### Examples
```bash
appman repair                      # scan all
appman repair firefox              # one app
appman repair firefox --github --from usebruno/bruno
```

---

## config
Show or change appman configuration.

```bash
appman config [flags]
```

### Aliases
- `cfg`

### Flags
| Flag | Alias | Description |
|------|-------|-------------|
| `--show` | `-s` | Show current configuration (default action) |
| `--set` | `-S` | Set a value (format: `key=value`) |
| `--reset` | `-r` | Reset all settings to defaults |

### Config Keys
| Key | Description |
|-----|-------------|
| `mirror` | Catalog mirror URL template (must contain `%s`) |
| `mirrorroot` | Base URL of the AppImage catalog |
| `localstore` | AppImage storage directory |
| `iconstore` | Icon storage directory |
| `indexstore` | Per-app metadata directory |
| `applicationstore` | Desktop entry directory |
| `customicontheme` | Use custom icon theme (`true`/`false`) |
| `integrate` | Desktop integration: `yes`, `no`, `ask` |
| `appimagesuffix` | Suffix for app names in menus |
| `github_token` | GitHub API token |

### Examples
```bash
appman config                      # interactive wizard
appman config --show               # show current
appman config --set localstore=/opt/appimages
appman config --set integrate=yes
appman config --set github_token=ghp_xxx
appman config --reset
```

---

## catalog
Manage application catalogs.

```bash
appman catalog <subcommand> [flags]
```

### Subcommands
| Command | Description |
|---------|-------------|
| `list` | List catalogs, status, priority |
| `enable` | Enable official, personal, or remote |
| `disable` | Disable official, personal, or remote |
| `add` | Add remote catalog (URL, GitHub, local file) |
| `remove` | Remove remote catalog |
| `update` | Refresh remote catalog cache |
| `edit` | Edit remote catalog name/origin |
| `move` | Change remote priority (up/down) |
| `priority` | Set remote priority position |
| `import` | Import catalog JSON as remote or personal |
| `apps` | Manage apps in local catalogs |
| `personal` | Manage personal catalog (shortcuts) |

### Examples
```bash
appman catalog list
appman catalog enable official
appman catalog add https://example.com/cat.json --name mycatalog
appman catalog personal add --slug usebruno/bruno
appman catalog personal refresh
```

---

## daemon
Run or install background update checker.

```bash
appman daemon [flags]
```

### Aliases
- `d`

### Flags
| Flag | Description |
|------|-------------|
| `--install` | Install systemd user unit for automatic checks |

### Examples
```bash
appman daemon              # run once in foreground
appman daemon --install    # install systemd timer
```

---

## version
Show version information.

```bash
appman version
```

### Aliases
- `v`

### Examples
```bash
appman version
appman v
```

---

## Requirements
- Linux with glibc
- FUSE (`libfuse2` or `libfuse3`)
- `update-desktop-database` (optional, for "Open with" menus)
- `systemd` (daemon auto-updates)
- `curl` or `wget` (downloads)

### Install Dependencies
**Ubuntu/Debian:**
```bash
sudo apt update && sudo apt install -y fuse libfuse2 xdg-utils systemd
```

**Fedora/RHEL:**
```bash
sudo dnf install -y fuse-libs xdg-utils systemd
```

**Arch Linux:**
```bash
sudo pacman -S fuse2 xdg-utils systemd
```

---

## Architecture Support
| Architecture | GOARCH | Supported |
|--------------|--------|-----------|
| x86_64 | amd64 | ✅ |
| i386/i686 | 386 | ✅ |
| ARM 32-bit | arm | ✅ |
| ARM 64-bit | arm64 | ✅ |