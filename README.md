<p align="center">
    <img src="assets/logo.svg" alt="appman" width=128 height=128>

<h2 align="center">⚡️ Appman</h2>

  <p align="center">
    The delightful package manager for AppImages
    <br>
    <a href="https://github.com/nikolya/appman/issues/new">Report bug</a>
    ·
    <a href="https://github.com/nikolya/appman/issues/new">Request feature</a>
  </p>
</p>

<div align="center">

[![Go Version](https://img.shields.io/github/go-mod/go-version/nikolya/appman)](https://go.dev/)
[![License](https://img.shields.io/github/license/nikolya/appman)](./LICENSE)
[![Build Status](https://img.shields.io/github/actions/workflow/status/nikolya/appman/go.yml?branch=main)](https://github.com/nikolya/appman/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/nikolya/appman)](https://goreportcard.com/report/github.com/nikolya/appman)
[![Go Reference](https://pkg.go.dev/badge/github.com/nikolya/appman.svg)](https://pkg.go.dev/github.com/nikolya/appman)

<img src="assets/zap-firefox-install.gif" alt="Appman Installing Firefox">

</div>

> Looking for the older Zap v1 (Python) implementation? Head over to [v1 branch](https://github.com/srevinsaju/zap/tree/v1).

## Summary

Appman is a command-line package manager for AppImages on Linux. It installs, updates, and manages AppImages from multiple sources — the AppImage catalog (appimage.github.io), GitHub releases, direct URLs, and local files — while handling desktop integration (icons, .desktop files, symlinks) automatically.

## Demo

![Appman Installing Firefox](assets/zap-firefox-install.gif)

*Installing Firefox with `appman install firefox`*

## Table of Contents

- [Getting Started](#getting-started)
  - [Automated Installation](#automated-installation)
  - [Manual Installation](#manual-installation)
  - [Building from Source](#building-from-source)
- [Features](#features)
  - [Installing AppImages](#installing-appimages)
  - [Updating AppImages](#updating-appimages)
  - [Configuration](#configuration)
  - [Daemon](#daemon)
  - [Search](#search)
  - [List Installed Apps](#list-installed-apps)
  - [Remove Apps](#remove-apps)
- [Command Reference](#command-reference)
  - [Global Flags](#global-flags)
  - [Install](#install)
  - [Update](#update)
  - [Self-Update](#self-update)
  - [Search](#search-1)
  - [Upgrade](#upgrade)
  - [Remove](#remove)
  - [List](#list)
  - [Init](#init)
  - [Daemon](#daemon-1)
- [Advanced Usage Examples](#advanced-usage-examples)
  - [CI/CD Integration](#cicd-integration)
  - [Scripting & Automation](#scripting--automation)
  - [Multi-Architecture Support](#multi-architecture-support)
  - [Custom Catalog Mirrors](#custom-catalog-mirrors)
- [Configuration Reference](#configuration-reference)
- [Requirements](#requirements)
- [Architecture Support](#architecture-support)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)
- [License](#license)

## Getting Started

### Automated Installation

For installing appman you can use our little [bash script](https://github.com/nikolya/appman/blob/main/install.sh).

The installer requires `curl`, `grep`, `jq` and `wget` (optional). Please make sure you have it installed.

**System-wide installation** (needs `sudo`):
```bash
curl https://raw.githubusercontent.com/nikolya/appman/main/install.sh | sudo bash -s
```

**Local installation** (requires `~/.local/bin` to be on `$PATH`):
```bash
curl https://raw.githubusercontent.com/nikolya/appman/main/install.sh | bash -s
```

> **Note:** Always check bash scripts before running as sudo. You can feel free to check out [install.sh](https://github.com/nikolya/appman/blob/main/install.sh), it's safe.

### Manual Installation

**System-wide installation** (needs `sudo`):
```bash
sudo wget https://github.com/nikolya/appman/releases/download/continuous/appman-amd64 -O /usr/local/bin/appman
sudo chmod +x /usr/local/bin/appman
appman --help
```

**Local installation** (requires `~/.local/bin` to be on `$PATH`):
```bash
mkdir -p ~/.local/bin
wget https://github.com/nikolya/appman/releases/download/continuous/appman-amd64 -O ~/.local/bin/appman
chmod +x ~/.local/bin/appman
appman --help
```

> **NOTE:** Replace `amd64` with your machine architecture. Supported architectures are listed in the [release](https://github.com/nikolya/appman/releases/tag/v2-continuous) page.

### Building from Source

```bash
git clone https://github.com/nikolya/appman.git
cd appman
go build -o appman .
./appman --help
```

## Features

### Installing AppImages

All AppImages from the [AppImage Catalog](https://appimage.github.io) and [AppImage catalog v2](https://g.srev.in/get-appimage) can be installed using appman with their registered name.

**Basic install from catalog:**
```bash
appman install element
```
Will ask you the version of Element you would like to install + download them and do all the hard work of integrating into your system (creating desktop files, icons, symlinks).

**Install from GitHub releases:**
```bash
appman install --github --from vscodium/vscodium
```
Will present options to choose the best version for your system.

**Install from direct URL:**
```bash
appman install --from https://f.sed.lol/wow.AppImage wow
```

**Integrate a locally downloaded AppImage:**
```bash
appman install libresprite ~/Downloads/Libresprite-x86_64.AppImage
```

**Using the `file://` protocol:**
```bash
appman install --from file:///home/username/Downloads/My_Super_Cool-x86_64.AppImage name_of_the_app_here
```
Here, `name_of_the_app_here` specifies the name of the application. This name will be used as a unique identification of the AppImage by appman in its internal database.

**Install specific version:**
```bash
appman install firefox --version 120.0
```

**Non-interactive install (for scripts/CI):**
```bash
appman install firefox --silent --select-first
```

**Install without desktop integration:**
```bash
appman install firefox --no-integrate
```

### Updating AppImages

AppImages can be optionally [automatically updated using the `appmand` daemon](#daemon), but to achieve this manually:

**Standard update (uses embedded update info for delta updates):**
```bash
appman update firefox
```
This will make use of the update information embedded within the AppImage, which if exists, will be used to 'delta-update' the latest version by downloading only the parts which have changed.

**Force full re-download (for AppImages without delta support):**
```bash
appman install zoom
```
To install the latest version of Zoom (or any app) as a fresh install.

**Update with AppImageUpdate (zsync delta):**
```bash
appman update firefox --with-au
```

**Force remove before update (clean slate):**
```bash
appman update firefox --force-remove
```

**Non-interactive update:**
```bash
appman update firefox --silent --select-first
```

#### Upgrade All Apps

Update all installed AppImages at once:
```bash
appman upgrade
```

With AppImageUpdate for supported apps:
```bash
appman upgrade --with-au
```

### Configuration

Interactively configure appman:
```bash
appman init
```
Answer all the questions that follow to customize your setup.

**Configuration file location:** `~/.config/appman/v2/config.ini`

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

### List Installed Apps

```bash
appman list
```

With full index paths:
```bash
appman list --index
```

Without colored output:
```bash
appman list --no-color
```

### Remove Apps

```bash
appman remove firefox
```

Remove multiple apps:
```bash
appman remove firefox element zoom
```

### Self-Update

Update appman itself:
```bash
appman self-update
```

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
| `--from` | | Repository slug or direct URL to AppImage |
| `--github` | | Use `--from` as GitHub repository slug |
| `--executable` | | Name of the executable |
| `--select-first` | | Disable prompts, select first option |
| `--update` | `-u` | Update installed apps while updating metadata |
| `--silent` | `-q`, `--no-interactive` | Non-interactive mode, less logging |
| `--no-filter` | | Show all AppImages regardless of architecture |
| `--version` | | Specific version to install |
| `--no-integrate` | | Skip desktop integration |

### Update

| Flag | Alias | Description |
|------|-------|-------------|
| `--executable` | | Executable name (unique identifier) |
| `--select-first` | | Disable prompts, select first option |
| `--with-au` | `--with-appimageupdate`, `--au` | Use AppImageUpdate for delta updates |
| `--force-remove` | | Force remove before updating |
| `--silent` | `-q`, `--no-interactive` | Non-interactive mode |
| `--no-filter` | | Show all AppImages regardless of architecture |

### Self-Update

| Flag | Description |
|------|-------------|
| (none) | Checks for updates and updates appman |

### Search

| Flag | Description |
|------|-------------|
| (none) | Interactive search or pass query as argument |

### Upgrade

| Flag | Alias | Description |
|------|-------|-------------|
| `--with-au` | `--with-appimageupdate` | Use AppImageUpdate for delta updates |

### Remove

| Flag | Description |
|------|-------------|
| (none) | App name(s) to remove |

### List

| Flag | Description |
|------|-------------|
| `--no-color` | Disable colored output |
| `--index` | Show full index paths |

### Init

| Flag | Description |
|------|-------------|
| (none) | Interactive configuration wizard |

### Daemon

| Flag | Description |
|------|-------------|
| `--install` | Install systemd user service |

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
          curl https://raw.githubusercontent.com/nikolya/appman/main/install.sh | sudo bash -s
      - name: Install test dependencies
        run: |
          appman install --silent --select-first firefox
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
    - curl https://raw.githubusercontent.com/nikolya/appman/main/install.sh | bash -s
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
appman install --silent --select-first firefox --version 120.0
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
# Export installed apps
appman list --no-color | awk '{print $1}' > my-apps.txt

# Import on another machine
while read -r app; do
    appman install --silent --select-first "$app"
done < my-apps.txt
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
appman install --no-filter firefox
# Then select the appropriate architecture from the list
```

### Custom Catalog Mirrors

**Use a custom mirror in config:**
```ini
# ~/.config/appman/v2/config.ini
Mirror = https://my-mirror.example.com/get-appimage/%s/core.json
MirrorRoot = https://my-mirror.example.com/get-appimage
```

**Or via environment variable:**
```bash
APPMAN_MIRROR=https://my-mirror.example.com/get-appimage/%s/core.json appman install firefox
```

## Configuration Reference

Configuration file: `~/.config/appman/v2/config.ini`

| Setting | Default | Description |
|---------|---------|-------------|
| `LocalStore` | `~/.local/share/appman/v2` | AppImage storage directory |
| `IconStore` | `~/.local/share/appman/v2/icons` | Icon storage directory |
| `IndexStore` | `~/.local/share/appman/v2/index` | AppImage metadata index directory |
| `ApplicationStore` | `~/.local/share/applications` | Desktop file directory |
| `Mirror` | `https://g.srev.in/get-appimage/%s/core.json` | Appman catalog URL template |
| `MirrorRoot` | `https://g.srev.in/get-appimage` | Appman catalog root URL |
| `Integrate` | `ask` | Desktop integration: `yes`, `no`, `ask` |
| `CustomIconTheme` | `false` | Use system icon theme instead of bundled icons |

Run `appman init` to configure interactively.

### Environment Variables

| Variable | Description |
|----------|-------------|
| `APPMAN_CONFIG_DIR` | Override config directory (default: `~/.config/appman/v2`) |
| `APPMAN_DATA_DIR` | Override data directory (default: `~/.local/share/appman/v2`) |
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

## Troubleshooting

### AppImage won't run

```bash
# Check FUSE is installed and working
fusermount -V

# Make sure the AppImage is executable
chmod +x ~/.local/share/appman/v2/firefox/firefox.AppImage

# Run with verbose output
~/.local/share/appman/v2/firefox/firefox.AppImage --verbose
```

### Desktop integration not working

```bash
# Re-run integration manually
appman install --from ~/.local/share/appman/v2/firefox/firefox.AppImage firefox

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
rm -rf ~/.local/share/appman/v2/index
appman search  # Will rebuild index
```

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for development setup, testing, and contribution guidelines.

## Contributors

Thanks to all contributors! 🙏

<a href="https://github.com/nikolya/appman/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=nikolya/appman" />
</a>

## License

MIT License

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

---

**Links:**
- [Changelog](./CHANGELOG.md)
- [Contributing](./CONTRIBUTING.md)
- [Issues](https://github.com/nikolya/appman/issues)
- [Releases](https://github.com/nikolya/appman/releases)