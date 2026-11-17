<p align="center">
    <img src="assets/logo.svg" alt="appman" width=128 height=128>

<h2 align="center">⚡️ Appman</h2>

  <p align="center">
    The delightful package manager for AppImages
    <br>
    <a href="https://github.com/FanSoftLab/appman/issues/new">Report bug</a>
    ·
    <a href="https://github.com/FanSoftLab/appman/issues/new">Request feature</a>
  </p>
</p>

<div align="center">

[![Go Version](https://img.shields.io/github/go-mod/go-version/FanSoftLab/appman)](https://go.dev/)
[![License](https://img.shields.io/github/license/FanSoftLab/appman)](./LICENSE)
[![Build Status](https://img.shields.io/github/actions/workflow/status/FanSoftLab/appman/go.yml?branch=main)](https://github.com/FanSoftLab/appman/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/FanSoftLab/appman)](https://goreportcard.com/report/github.com/FanSoftLab/appman)
[![Go Reference](https://pkg.go.dev/badge/github.com/FanSoftLab/appman.svg)](https://pkg.go.dev/github.com/FanSoftLab/appman)

</div>

## Screenshots

<div align="center">
  <img src="assets/appman-1.png" alt="Appman main interface" width="45%">
  <img src="assets/appman-2.png" alt="Appman search" width="45%">
  <br>
  <img src="assets/appman-3.png" alt="Appman install" width="45%">
  <img src="assets/appman-4.png" alt="Appman list" width="45%">
  <br>
  <img src="assets/appman-5.png" alt="Appman info" width="45%">
  <img src="assets/appman-6.png" alt="Appman update" width="45%">
</div>

## Origin

**Appman is a fork of [Zap](https://github.com/srevinsaju/zap)** by [Srevin Saju](https://github.com/srevinsaju).

Zap is a delightful command-line package manager for AppImages. Appman continues that work under a new name, with additional features and maintenance. The original project remains available at [github.com/srevinsaju/zap](https://github.com/srevinsaju/zap); the Python-based Zap v1 lives on the [v1 branch](https://github.com/srevinsaju/zap/tree/v1).

Both projects are released under the **MIT License**. Forking, renaming, and redistributing are explicitly allowed; the original copyright notice is retained in [`LICENSE`](./LICENSE). See [License & attribution](#license--attribution) below.

## Summary

**Appman** is a command-line package manager for [AppImages](https://appimage.org/) on Linux.

It can:

- **Install** AppImages from the public AppImage catalog, GitHub Releases, direct HTTPS URLs, or local files (`file://` / path)
- **Update** one app (`update`) or all apps (`upgrade`), with optional zsync / AppImageUpdate when available
- **Search** the catalog interactively (fuzzy finder, categories, install from results)
- **Integrate** apps into the desktop (icons, `.desktop` files, `~/.local/bin` symlinks)
- **Track** install/update **history** per app
- **Export / import** installed app lists (pin versions or take latest)
- Manage **multiple application catalogs**: official, personal, and remote (JSON on GitHub or disk)
- Run a **systemd user daemon** that periodically checks for updates

Configuration lives in **`~/.config/appman/config.json`**. App data defaults to **`~/.local/applications`**.

Third-party libraries and licenses: see [`LICENSES.md`](./LICENSES.md).

## Table of Contents

- [Getting Started](#getting-started)
  - [Automated Installation](#automated-installation)
  - [Manual Installation](#manual-installation)
  - [Building from Source](#building-from-source)
- [Features](#features)
  - [Installing AppImages](#installing-appimages)
  - [Updating AppImages](#updating-appimages)
  - [Interactive search](#search)
  - [List, info & history](#list-info--history)
  - [Export & import](#export--import)
  - [Application catalogs](#application-catalogs)
  - [Configuration](#configuration)
  - [Daemon](#daemon)
  - [Remove apps](#remove-apps)
- [Command Reference](#command-reference)
  - [Global Flags](#global-flags)
  - [Install](#install)
  - [Update](#update)
  - [Search](#search-1)
  - [Upgrade](#upgrade)
  - [Remove](#remove)
  - [List](#list)
  - [Export](#export)
  - [Import](#import)
  - [Catalog](#catalog)
  - [Repair](#repair)
  - [Daemon](#daemon-1)
- [Versioning](#versioning)
- [Advanced Usage Examples](#advanced-usage-examples)
  - [CI/CD Integration](#cicd-integration)
  - [Scripting & Automation](#scripting--automation)
  - [Multi-Architecture Support](#multi-architecture-support)
  - [Custom Catalog Mirrors](#custom-catalog-mirrors)
- [Configuration Reference](#configuration-reference)
- [Requirements](#requirements)
- [Architecture Support](#architecture-support)
- [Application catalogs](#application-catalogs)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)
- [License & attribution](#license--attribution)

## Getting Started

### Automated Installation (curl)

Requires `curl` and a POSIX shell. Optional: `wget` for manual binary download.

Always review scripts before piping to a shell — especially with `sudo`:
- [install.sh](https://github.com/FanSoftLab/appman/blob/main/install.sh)
- [uninstall.sh](https://github.com/FanSoftLab/appman/blob/main/uninstall.sh)

#### Install

**User install** (`~/.local/bin` — ensure it is on `$PATH`):
```bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/main/install.sh | bash
```

**System-wide** (`/usr/local/bin`, needs write access):
```bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/main/install.sh | sudo bash -s -- --prefix /usr/local
```

**Pass options after `-s --`:**
```bash
# Install a specific binary from a URL or path
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/main/install.sh | bash -s -- --from https://github.com/FanSoftLab/appman/releases/download/continuous/appman-amd64

# Non-interactive
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/main/install.sh | bash -s -- -y
```

#### Uninstall

**Remove binary only** (prompts before touching config / AppImage data):
```bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/main/uninstall.sh | bash
```

**Also remove config** (`~/.config/appman`):
```bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/main/uninstall.sh | bash -s -- -y --purge-config
```

**Full purge** (config + AppImage data directory):
```bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/main/uninstall.sh | bash -s -- -y --purge-all
```

> Prefer downloading and reading the script first:
> ```bash
> curl -fsSL -o /tmp/appman-install.sh https://raw.githubusercontent.com/FanSoftLab/appman/main/install.sh
> less /tmp/appman-install.sh
> bash /tmp/appman-install.sh
> ```

### Manual Installation

**System-wide installation** (needs `sudo`):
```bash
sudo wget https://github.com/FanSoftLab/appman/releases/download/continuous/appman-amd64 -O /usr/local/bin/appman
sudo chmod +x /usr/local/bin/appman
appman --help
```

**Local installation** (requires `~/.local/bin` to be on `$PATH`):
```bash
mkdir -p ~/.local/bin
wget https://github.com/FanSoftLab/appman/releases/download/continuous/appman-amd64 -O ~/.local/bin/appman
chmod +x ~/.local/bin/appman
appman --help
```

> **NOTE:** Replace `amd64` with your machine architecture. Supported architectures are listed in the [release](https://github.com/FanSoftLab/appman/releases/tag/v2-continuous) page.

### install.sh / uninstall.sh (from a git clone)

```bash
./install.sh
./install.sh --build
./install.sh --from ./dist/appman-linux-amd64
./install.sh --prefix /usr/local

./uninstall.sh
./uninstall.sh -y --purge-config
./uninstall.sh -y --purge-all
```

Same scripts over **cURL** (no clone):

```bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/main/install.sh | bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/main/install.sh | bash -s -- --prefix /usr/local
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/main/uninstall.sh | bash -s -- -y --purge-all
```

Binary removal is unconditional (when found). Config and AppImage data require confirmation or `--purge-*` flags.

### Building from Source


```bash
git clone git@github.com-fansoftlab:FanSoftLab/appman.git
cd appman
go build -o appman .
./appman --help
```

## Quick start examples

```bash
# First run: defaults are written to ~/.config/appman/config.json
appman config

# Install from the official AppImage catalog by short name
appman install element

# Install from GitHub Releases
appman install --github --from usebruno/bruno bruno

# Search (interactive), install with Tab from results
appman search
appman search -c Office

# Update one app / all apps
appman update bruno
appman upgrade
appman upgrade --dry-run

# Inspect
appman list
appman info bruno
appman history bruno

# Personal catalog (GitHub apps you care about)
appman catalog personal add --slug usebruno/bruno -e bruno
appman catalog personal edit --summary "API client" --categories "Development,Network" bruno
appman catalog list

# Backup installed set
appman export apps.json
appman import apps.json --latest
```

## Features


### Installing AppImages

All AppImages from the [AppImage Catalog](https://appimage.github.io) and [AppImage catalog v2](https://g.srev.in/get-appimage) can be installed using appman with their registered name.

**Basic install from catalog:**
```bash
appman install element
```
Will ask you the version of Element you would like to install + download them and do all the hard work of integrating into your system (creating desktop files, icons, symlinks).

**Install from GitHub Releases:**

Use `--github` and `--from OWNER/REPO`. Optionally pass a local name for the binary.

```bash
# Interactive: choose release and AppImage asset
appman install --github --from usebruno/bruno bruno

# Same, binary name defaults to the repo name ("bruno")
appman install --github --from usebruno/bruno

# Other examples
appman install --github --from vscodium/vscodium vscodium
appman install --github --from appimage/AppImageKit appimagetool --executable appimagetool

# Non-interactive (CI / scripts): latest stable + matching arch, no prompts
appman install --github --from usebruno/bruno bruno --select-first --silent
```

| Flag | Meaning |
|------|---------|
| `--github` | Treat `--from` as a GitHub `owner/repo` slug |
| `--from owner/repo` | Repository that publishes `.AppImage` assets on Releases |
| `bruno` (argument) | Local name / symlink in `~/.local/bin` (optional; defaults to repo name) |
| `--executable NAME` | Override the binary name |
| `--select-first` | Auto-pick latest release and best matching asset |
| `--silent` / `-q` | No interactive questions |

**Install from a direct URL:**
```bash
appman install --from https://example.com/App-x86_64.AppImage
appman install --from https://example.com/App-x86_64.AppImage --executable <appname>
```
Without `--executable` / `<appname>`, the local name is taken from the file basename.

**Install from a local path** (already downloaded AppImage):
```bash
appman install --from ./App-x86_64.AppImage
appman install --from /home/user/Downloads/App-x86_64.AppImage --executable <appname>
appman install --from ~/Downloads/App-x86_64.AppImage --executable <appname>
```
Relative and absolute paths are accepted; appman converts them to `file://` internally.

**Using the `file://` protocol explicitly:**
```bash
appman install --from file:///path/to/App.AppImage
appman install --from file:///path/to/App.AppImage --executable <appname>
```
Use an absolute path after `file://` (three slashes: `file://` + `/path/...`).

`<appname>` / `--executable` is the unique name in appman’s index and the symlink in `~/.local/bin`.

**Install specific version:**
```bash
appman install <appname> --version 120.0
```

**Catalog without AppImage candidate:** if the AppImage catalog has no installable release (`core.json` empty), appman tries the app’s **GitHub** link from the catalog index automatically.

**Non-interactive install (for scripts/CI):**
```bash
appman install <appname> --silent --select-first
```

**Install without desktop integration:**
```bash
appman install <appname> --no-integrate
```

### Updating AppImages

AppImages can be optionally [automatically updated using the `appmand` daemon](#daemon), or updated manually:

**Update one app** (name required):
```bash
appman update <appname>
appman update <appname> --silent
```
Uses embedded update info (zsync) when available; otherwise checks the original install source (catalog / GitHub). GitHub checks use a fast `GetLatestRelease` path with a network timeout so large repos (e.g. FreeCAD) do not hang.

**Update all installed apps:**
```bash
appman upgrade
appman upgrade --dry-run    # check only — no download
appman upgrade --check      # same as --dry-run
```
Non-interactive bulk update (like `apt upgrade`). A failure for one app does not stop the rest.

**Safety during updates**
- The old install is not wiped before the new binary is verified (ELF check).
- Missing `.desktop` files no longer remove the app; desktop integration is best-effort.
- Asset selection prefers the same app name / previous asset so a multi-AppImage GitHub release cannot replace the wrong binary.
- `--force-remove` still does a full remove-then-install; if reinstall fails, index metadata is restored when possible and a clear recovery message is shown.

**Update with AppImageUpdate (zsync delta):**
```bash
appman update <appname> --with-au
```

**Force remove before update (clean slate):**
```bash
appman update <appname> --force-remove
```

**Non-interactive update:**
```bash
appman update <appname> --silent --select-first
```

### Configuration

Interactively configure appman:
```bash
appman config
```
Answer all the questions that follow to customize your setup.

**Configuration file location:** `~/.config/appman/config.json`

Catalog settings: `~/.config/appman/catalogs.json`

### Daemon

`appmand` is an Appman daemon which periodically checks for updates.

**Install systemd user service:**
```bash
appman daemon --install
```
This will install a `systemd` service at the user level, which will spawn `appman daemon` to auto-update AppImages.

**Run daemon manually (sync once):**
```bash
appman daemon
```

**Check daemon status:**
```bash
systemctl --user status appman-daemon
```

**View daemon logs:**
```bash
journalctl --user -u appman-daemon -f
```

### Search

Search the Appman AppImage catalog interactively:
```bash
appman search
```

Search with a query (non-interactive):
```bash
appman search firefox
```

### List, info & history

```bash
appman list                 # installed apps: name, version, size, updated
appman info <appname>       # detailed metadata (source, path, integration, history)
appman history              # all events, newest first
appman history <appname>    # events for one app
```

History records install and update actions (removed together with the app on uninstall).

### Export & Import

Export the list of installed AppImages to a portable JSON file and restore them later (or on another machine).

```bash
# Export all installed apps
appman export apps.json
appman export -o ~/appman-apps.json
appman export > my-apps.json          # stdout

# Import — prefer versions recorded in the file (pinned when possible)
appman import apps.json

# Import — always install the newest available release
appman import apps.json --latest

# Non-interactive (scripts / CI)
appman import apps.json --latest --yes
appman import apps.json --reinstall --yes
```

| Flag | Description |
|------|-------------|
| *(default)* | Prefer **pinned versions** from the export file |
| `--latest`, `-l` | Install newest releases even if the file lists an older version |
| `--yes`, `-y` | Skip confirmation prompt |
| `--reinstall` | Install even if the app is already present |
| `--silent`, `-q` | Fewer interactive prompts |

Already-installed apps are skipped unless `--reinstall` is set. The export includes name, version, source (catalog / GitHub / URL), and integration preference.

### Remove Apps

```bash
appman remove <appname>
```

Remove multiple apps:
```bash
appman remove <appname> element zoom
```

### Updating appman itself

Automatic self-update (`appman self-update`) is **temporarily disabled**.
Install a newer build manually from the [Releases](https://github.com/FanSoftLab/appman/releases) page when available, or rebuild from source.

## Command Reference

Run `appman --help` or `appman <command> --help` for detailed usage.

### Global Flags

| Flag | Description |
|------|-------------|
| `--help`, `-h` | Show help |
| `--version`, `-v` | Show version |

### Install

| Flag | Alias | Description |
|------|-------|-------------|
| `--from` | | GitHub slug, https URL, local path, or `file://` URI |
| `--github` | | Use `--from` as GitHub repository slug |
| `--executable` | | Name of the executable |
| `--select-first` | | Disable prompts, select first option |
| `--update` | `-u` | Update installed apps while updating metadata |
| `--silent` | `-q`, `--no-interactive` | Non-interactive mode, less logging |
| `--no-filter` | | Show all AppImages regardless of architecture |
| `--version` | | Specific version to install |
| `--no-integrate` | | Skip desktop integration |

### Update

Requires an app name: `appman update <name>`. Use `appman upgrade` for all apps.

| Flag | Alias | Description |
|------|-------|-------------|
| `--executable` | | Executable name (unique identifier) |
| `--select-first` | | Disable prompts, select first option |
| `--with-au` | `--with-appimageupdate`, `--au` | Use AppImageUpdate for delta updates |
| `--no-au` | | Skip zsync; use catalog/GitHub only |
| `--force` | | Reinstall even if version looks the same |
| `--pre` | | Allow GitHub prereleases |
| `--force-remove` | | Force remove before updating |
| `--silent` | `-q`, `--no-interactive` | Non-interactive mode |
| `--no-filter` | | Show all AppImages regardless of architecture |

### Search

| Flag | Description |
|------|-------------|
| (none) | Interactive search or pass query as argument |

### Upgrade

Updates **all** installed AppImages (non-interactive). No app name argument.

```bash
appman upgrade
appman upgrade --dry-run
appman upgrade --check
```

| Flag | Alias | Description |
|------|-------|-------------|
| `--dry-run` | `--check`, `-n` | Only report which apps have updates; do not download or install |

### Remove

| Flag | Description |
|------|-------------|
| (none) | App name(s) to remove |

### List

| Flag | Description |
|------|-------------|
| `--no-color` | Disable colored output |
| `--index` | Show full index paths |


### Export

```bash
appman export [file]
appman export -o apps.json
appman export > my-apps.json
```

Writes a JSON manifest of all installed apps. Omit the path or use `-` to write to stdout.

Fields per app: `executable`, `version`, `source`, `slug` / `from`, `integrated`.

Example:
```json
{
  "format": "appman-export",
  "version": 1,
  "exported_at": "2026-10-01T12:00:00Z",
  "apps": [
    {
      "executable": "bruno",
      "version": "v4.2.0",
      "source": "git.github",
      "slug": "usebruno/bruno",
      "integrated": true
    }
  ]
}
```

### Import

```bash
appman import <file>
appman import apps.json              # prefer versions recorded in the file
appman import apps.json --latest     # always install newest available
appman import apps.json --yes --reinstall
```

| Flag | Description |
|------|-------------|
| *(default)* | Prefer **pinned versions** from the export (GitHub tag / catalog tag when available) |
| `--latest`, `-l` | Install newest releases even if the file lists an older version |
| `--yes`, `-y` | Skip confirmation |
| `--reinstall` | Install even if the app is already present |
| `--silent`, `-q` | Fewer interactive prompts |

Already-installed apps are skipped unless `--reinstall` is set. Use a file produced by `appman export`.



### Catalog

Manage official, personal, and remote application catalogs.

```bash
appman catalog list
appman catalog enable|disable official|personal|<remote-id>
appman catalog add <url> [--name ID]
appman catalog remove <remote-id>
appman catalog edit <remote-id> --name NAME --origin URL
appman catalog move <remote-id> up|down
appman catalog priority <remote-id> <n>
appman catalog import ./catalog.json --as-personal

# Apps inside a local catalog (GitHub slug; install not required)
appman catalog apps list
appman catalog apps add --slug owner/repo [-e name]
appman catalog apps remove <appname>
appman catalog apps edit --summary "..." --categories "Network"
appman catalog apps edit --slug owner/repo --homepage https://...

appman catalog personal show
appman catalog personal add --slug owner/repo [-e name]
appman catalog personal add <installed-github-app>
appman catalog personal remove|edit|clear|export …
```

See [Application catalogs](#application-catalogs).

### Info

```bash
appman info <appname>
```

Shows path, version, source (catalog / GitHub / URL), integration status, size, and recent history.

### History

```bash
appman history
appman history <appname>
```

### Repair

Fix install metadata so automatic updates work (source type, GitHub slug, asset pattern).

```bash
appman repair                     # scan all apps
appman repair <appname>             # one app
appman repair bruno --github -f usebruno/bruno
```

When using `--github` / `--from`, the **app name is required** (avoids retargeting every install by mistake).

| Flag | Description |
|------|-------------|
| `--github` | Set source to GitHub; requires `--from owner/repo` and an app name |
| `--from` | GitHub `owner/repo` or catalog slug |

### Init

| Flag | Description |
|------|-------------|
| (none) | Interactive configuration wizard |

### Daemon

| Flag | Description |
|------|-------------|
| `--install` | Install systemd user service |

## Versioning

Appman follows **[Semantic Versioning](https://semver.org/)** (`MAJOR.MINOR.PATCH`) for tagged releases, as documented in [CHANGELOG.md](./CHANGELOG.md).

| Source of version | How it is determined |
|-------------------|----------------------|
| **Git tags** | Preferred. `git describe --tags` (e.g. `v0.3.1`) |
| **Build script** | `./build.sh -v <version>` embeds the string via `-ldflags` into `BuildVersion` |
| **Dev builds** | If no tag is present: short commit hash, or `(local dev build)` |
| **Build metadata** | `BuildTime` (UTC) and optional `BuildSource` (e.g. `github`) are also embedded at compile time |

Check the running binary:

```bash
appman version
# or
appman --version
```

Example output shape:

```text
appman Build:v0.3.1 2026-09-27T12:00:00Z
```

**Release channels (when published):**

- **Tagged releases** (`vX.Y.Z`) — stable snapshots matching the changelog
- **`continuous`** — optional rolling builds from the main branch (not a semver tag; use only if you accept breakage)

> **Note:** AppImage *packages* managed by appman use whatever version tags the upstream project publishes (catalog / GitHub Releases). That is independent of appman’s own version.

## Advanced Usage Examples


### CI/CD Integration

**GitHub Actions - Install and test with AppImages:**
```yaml
name: Test with AppImages
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Install appman
        run: |
          curl https://raw.githubusercontent.com/FanSoftLab/appman/main/install.sh | sudo bash -s
      - name: Install test dependencies
        run: |
          appman install <appname> --silent --select-first
          appman install --silent --select-first element
      - name: Run tests
        run: |
          firefox --version
          element --version
```

**GitLab CI:**
```yaml
stages:
  - test

test_appimages:
  stage: test
  image: ubuntu:22.04
  before_script:
    - apt-get update && apt-get install -y curl wget fuse libfuse2
    - curl https://raw.githubusercontent.com/FanSoftLab/appman/main/install.sh | bash -s
  script:
    - export PATH="$HOME/.local/bin:$PATH"
    - appman install --silent --select-first vscodium
    - vscodium --version
```

### Scripting & Automation

**Bulk install from a list:**
```bash
#!/bin/bash
apps=("firefox" "element" "vscodium" "obsidian" "discord")
for app in "${apps[@]}"; do
    appman install --silent --select-first "$app"
done
```

**Install specific versions for reproducibility:**
```bash
#!/bin/bash
# Lock versions for consistent environments
appman install <appname> --silent --select-first --version 120.0
appman install --silent --select-first element --version 1.11.49
appman install --silent --select-first vscodium --version 1.85.1
```

**Update all apps in a script:**
```bash
#!/bin/bash
# Update all installed apps
appman upgrade --with-au

# Or update specific apps
for app in firefox element vscodium; do
    appman update --silent --select-first "$app"
done
```

**Export/Import app list:**
```bash
# Export installed apps (JSON manifest with versions and sources)
appman export apps.json

# Import on another machine — pinned versions from the file
appman import apps.json --yes

# Or always install the latest releases
appman import apps.json --latest --yes
```

### Multi-Architecture Support

**Cross-compile for different architectures:**
```bash
# Build for ARM64
GOARCH=arm64 go build -o appman-arm64 .

# Build for 386
GOARCH=386 go build -o appman-386 .

# Build for ARM
GOARCH=arm go build -o appman-arm .
```

**Install specific architecture AppImage:**
```bash
# Force architecture selection
appman install <appname> --no-filter
# Then select the appropriate architecture from the list
```

### Custom Catalog Mirrors

**Use a custom mirror in config:**
```ini
# ~/.config/appman/config.json
Mirror = https://my-mirror.example.com/get-appimage/%s/core.json
MirrorRoot = https://my-mirror.example.com/get-appimage
```

**Or via environment variable:**
```bash
APPMAN_MIRROR=https://my-mirror.example.com/get-appimage/%s/core.json appman install <appname>
```

## UI style guide

Terminal output conventions (colours, layout, cancel behaviour): [docs/ui-style.md](docs/ui-style.md).

## GitHub API token

Unauthenticated GitHub API access is limited (~60 requests/hour). For `catalog personal refresh`, installs and updates from GitHub, set a token.

**Option 1 — config** (persisted in `~/.config/appman/config.json`):
```bash
appman config --set github_token=ghp_your_token_here
appman config --show
```

**Option 2 — environment** (overrides config when set):
```bash
export GITHUB_TOKEN=ghp_your_token_here
# also accepted: GH_TOKEN, APPMAN_GITHUB_TOKEN
```

Create a classic token with **public_repo** (or fine-grained read access to public repos).  
Priority: **env > config**. The token is masked in `appman config --show`.

## Configuration Reference

Configuration file: `~/.config/appman/config.json`

| Setting | Default | Description |
|---------|---------|-------------|
| `LocalStore` | `~/.local/applications` | AppImage storage directory |
| `IconStore` | `~/.local/applications/icons` | Icon storage directory |
| `IndexStore` | `~/.local/applications/index` | AppImage metadata index directory |
| `ApplicationStore` | `~/.local/share/applications` | Desktop file directory |
| `Mirror` | `https://g.srev.in/get-appimage/%s/core.json` | Appman catalog URL template |
| `MirrorRoot` | `https://g.srev.in/get-appimage` | Appman catalog root URL |
| `Integrate` | `ask` | Desktop integration: `yes`, `no`, `ask` |
| `CustomIconTheme` | `false` | Use system icon theme instead of bundled icons |

Run `appman config` to configure interactively.

### Environment Variables

| Variable | Description |
|----------|-------------|
| `APPMAN_CONFIG_DIR` | Override config directory (default: `~/.config/appman`) |
| `APPMAN_DATA_DIR` | Override data directory (default: `~/.local/applications`) |
| `APPMAN_MIRROR` | Override catalog mirror URL template |
| `APPMAN_MIRROR_ROOT` | Override catalog mirror root URL |
| `DEBUG` | Enable debug logging |

## Requirements

- Linux with glibc
- FUSE (for running AppImages) - `libfuse2` or `libfuse3`
- `xdg-desktop-menu`, `xdg-icon-resource` (for desktop integration)
- `systemd` (for daemon auto-updates)
- `curl` or `wget` (for downloads)

### Installing Dependencies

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

## Architecture Support

| Architecture | GOARCH | Supported |
|--------------|--------|-----------|
| x86_64 | amd64 | ✅ |
| i386/i686 | 386 | ✅ |
| ARM 32-bit | arm | ✅ |
| ARM 64-bit | arm64 | ✅ |


## Application catalogs

**Catalogs** are lists of apps used for **search** and **install by short name** (`appman install <appname>`).  
They do **not** affect `appman install --github` / `--from <url>` or updates of already installed apps.

### What is “official”?

**official** is the built-in **AppImage catalog** — the public index behind `MirrorRoot` in config (by default the community AppImage index, e.g. appimage.github.io / g.srev.in).

| Name | Meaning |
|------|---------|
| **official** | Remote AppImage catalog from config (`Mirror` / `MirrorRoot`). Thousands of apps. Can be turned off. |
| **personal** | **Your** local catalog only (one file on disk). You add/remove apps; no uploads, no PRs. |
| **remote** | Extra catalogs you attach (GitHub repo, HTTPS JSON, or local file). Any number. |

You can run with only personal, only official, only remotes, or any mix.  
If **all** are disabled, `search` and `install <name>` tell you how to enable them again.

### Commands

```bash
appman catalog list                         # status + priority (PRI column)
appman catalog enable official|personal|<remote-id>
appman catalog disable official|personal|<remote-id>
```

### Managing apps in a local catalog

Entries are **GitHub** apps only (`owner/repo`). The app does **not** need to be installed first if you pass `--slug`.

```bash
# List apps in personal (default) or another local catalog
appman catalog apps list
appman catalog apps list personal

# Add by GitHub slug (not necessarily installed)
appman catalog apps add --slug owner/repo
appman catalog apps add --slug owner/repo -e myname
appman catalog apps add personal --slug owner/repo

# Remove / edit
appman catalog apps remove <appname>
appman catalog apps edit --summary "..." --categories "Network"
appman catalog apps edit --slug owner/repo --homepage https://...
appman catalog apps edit <appname> -e newname
```

Same for the **personal** shortcut commands:

```bash
appman catalog personal show
appman catalog personal add --slug owner/repo [-e name]
appman catalog personal add <installed-github-app>   # must already be installed from GitHub
appman catalog personal remove <appname>
appman catalog personal edit --summary "..." --categories "Office,Utility"
appman catalog personal edit --slug owner/repo --homepage https://...
appman catalog personal edit <appname> --executable newname
appman catalog personal clear [--yes]
appman catalog personal export [file]
```

After a normal (non-silent) **GitHub** install you may be asked:

```text
? Add <appname> to your personal app catalog? [y/N]
```

### Remote catalogs (sources)

```bash
appman catalog add <url|github-repo|path> [--name ID]
appman catalog remove <remote-id>
appman catalog update [remote-id]
appman catalog edit <remote-id> --name NAME --origin URL
appman catalog move <remote-id> up|down     # priority among remotes
appman catalog priority <remote-id> <n>     # 1 = highest remote
appman catalog import <url|path> [--as-personal] [--force]
```

For a remote added from a **local file** (`file://` or path), `catalog apps add|remove|edit` can change its entries.  
HTTP/GitHub remotes are read-only in appman — change the upstream JSON or `import --as-personal`.

Install still works without any catalog:

```bash
appman install --github -f owner/repo <appname>
appman install --from <url> --executable <appname>
```


## Troubleshooting

### Update safety & checks

- Use `appman upgrade --dry-run` to see which apps would update without downloading.
- If an update fails, other apps in the same `upgrade` run continue.
- After a failed `--force-remove` update, reinstall with `appman install <name>` (index may have been restored).
- Repair a broken GitHub source: `appman repair <name> --github -f owner/repo`.


### AppImage won't run

```bash
# Check FUSE is installed and working
fusermount -V

# Make sure the AppImage is executable
chmod +x ~/.local/applications/firefox/firefox.AppImage

# Run with verbose output
~/.local/applications/firefox/firefox.AppImage --verbose
```

### Desktop integration not working

```bash
# Re-run integration manually
appman install --from ~/.local/applications/firefox/firefox.AppImage firefox

# Or check xdg tools are installed
which xdg-desktop-menu xdg-icon-resource
```

### Daemon not updating

```bash
# Check service status
systemctl --user status appman-daemon

# Check logs
journalctl --user -u appman-daemon -n 50

# Restart daemon
systemctl --user restart appman-daemon
```

### Permission issues

```bash
# Fix permissions on data directory
chmod -R u+rwX ~/.local/share/appman
chmod -R u+rwX ~/.config/appman
```

### Clear cache and rebuild index

```bash
rm -rf ~/.local/applications/index
appman search  # Will rebuild index
```

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for development setup, testing, and contribution guidelines.

## Contributors

Thanks to all contributors! 🙏

<a href="https://github.com/FanSoftLab/appman/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=FanSoftLab/appman" />
</a>

## License & attribution

Appman is distributed under the **MIT License**. See [`LICENSE`](./LICENSE).

### Upstream

This project is a **fork** of [Zap](https://github.com/srevinsaju/zap) (© 2020–2023 Srevin Saju).  
MIT allows use, modification, redistribution, and private or commercial use, provided the original copyright notice and license text are preserved — which they are.

### Practical notes

| Topic | Status |
|-------|--------|
| Forking & renaming | Allowed under MIT |
| Keeping upstream copyright | Required — present in `LICENSE` |
| Adding fork contributors’ copyright | Allowed and recommended |
| Trademark on the name “Zap” | Unlikely to block a clearly distinct name (“Appman”); do not present Appman as the official Zap project |
| Patents / copyleft | MIT is permissive; no copyleft obligations toward Zap users |
| Self-update of appman | Temporarily disabled; distribute builds via Releases or source |

When redistributing Appman (binaries or source), include the `LICENSE` file (or equivalent notice) with the package.

Third-party library licenses and attributions are listed in [`LICENSES.md`](./LICENSES.md).

---

**Links:**
- [Zap (upstream)](https://github.com/srevinsaju/zap)
- [Changelog](./CHANGELOG.md)
- [Contributing](./CONTRIBUTING.md)
- [Third-party licenses](./LICENSES.md)
- [Issues](https://github.com/FanSoftLab/appman/issues)
- [Releases](https://github.com/FanSoftLab/appman/releases)
