<p align="center">
    <img src="https://github.com/srevinsaju/zap/raw/main/assets/logo.svg" alt="zap Zap" width=128 height=128>

<h2 align="center">⚡️ Zap</h2>

  <p align="center">
    The delightful package manager for AppImages
    <br>
    <a href="https://github.com/srevinsaju/zap/issues/new">Report bug</a>
    ·
    <a href="https://github.com/srevinsaju/zap/issues/new">Request feature</a>
  </p>
</p>

<div align="center">

[![Go Version](https://img.shields.io/github/go-mod/go-version/srevinsaju/zap)](https://go.dev/)
[![License](https://img.shields.io/github/license/srevinsaju/zap)](./LICENSE)
[![Build Status](https://img.shields.io/github/actions/workflow/status/srevinsaju/zap/go.yml?branch=main)](https://github.com/srevinsaju/zap/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/srevinsaju/zap)](https://goreportcard.com/report/github.com/srevinsaju/zap)
[![Go Reference](https://pkg.go.dev/badge/github.com/srevinsaju/zap.svg)](https://pkg.go.dev/github.com/srevinsaju/zap)
[![Mentioned in Awesome AppImage](https://awesome.re/mentioned-badge-flat.svg)](https://github.com/AppImage/awesome-appimage)

<img src="assets/zap-firefox-install.gif" alt="Zap Installing Firefox">

</div>

> Looking for the older Zap v1 (Python) implementation? Head over to [v1 branch](https://github.com/srevinsaju/zap/tree/v1).

## Summary

Zap is a command-line package manager for AppImages on Linux. It installs, updates, and manages AppImages from multiple sources — the AppImage catalog (appimage.github.io), GitHub releases, direct URLs, and local files — while handling desktop integration (icons, .desktop files, symlinks) automatically.

## Demo

![Zap Installing Firefox](assets/zap-firefox-install.gif)

*Installing Firefox with `zap install firefox`*

## Getting Started

### Automated Installation

For installing zap you can use our little [bash script](https://github.com/srevinsaju/zap/blob/main/install.sh).

The installer requires `curl`, `grep` `jq` and `wget` (optional). Please make sure you have it installed.

For system-wide installation (needs `sudo`)
```bash
curl https://raw.githubusercontent.com/srevinsaju/zap/main/install.sh | sudo bash -s
```

**Note:** Always Check bash scripts before running as sudo. You can feel free to check out install.sh, it's safe.

For local installation run
```bash
curl https://raw.githubusercontent.com/srevinsaju/zap/main/install.sh | bash -s
```

### Manual Installation

For system-wide installation (needs `sudo`)
```bash
sudo wget https://github.com/srevinsaju/zap/releases/download/continuous/zap-amd64 -O /usr/local/bin/zap
sudo chmod +x /usr/local/bin/zap
zap --help
```

For local installation, (requires `~/.local/bin` to be on `$PATH`)
```bash
mkdir -p ~/.local/bin
wget https://github.com/srevinsaju/zap/releases/download/continuous/zap-amd64 -O ~/.local/bin/zap
chmod +x ~/.local/bin/zap
zap --help
```

> **NOTE:** Replace `amd64` with your machine architecture. Supported architectures are listed in the [release](https://github.com/srevinsaju/zap/releases/tag/v2-continuous) page

### Building from Source

```bash
git clone https://github.com/srevinsaju/zap.git
cd zap
go build -o zap .
./zap --help
```

## Features

### Installing AppImages

All AppImages from the [AppImage Catalog](https://appimage.github.io) and [AppImage catalog v2](https://g.srev.in/get-appimage) can be installed using zap with their registered name.

```bash
zap install element
```
will ask you the version of element you would like to install + download them and do all the hard work of integrating into your system, i.e creating desktop files, etc.

You can also install appimages from GitHub releases

```bash
zap install --github --from vscodium/vscodium
```
will put some options which will let you choose the best version for your system.

It is also possible to install AppImage from URLs

```bash
zap install --from https://f.sed.lol/wow.AppImage wow
```

To integrate a locally downloaded AppImage,
```bash
zap install libresprite ~/Downloads/Libresprite-x86_64.AppImage
```

... or using the `file://` protocol
```bash
zap install --from file:///home/username/Downloads/My_Super_Cool-x86_64.AppImage name_of_the_app_here
```
here, `name_of_the_app_here` specifies the name of the application. This name will be used as a unique identification of the AppImage, by zap, in its internal database.

### Updating AppImages

AppImages can be optionally, [automatically updated using the `zapd`](#daemon), but to achieve this manually, you need to
```bash
zap update firefox
```
This will make use of the update information embedded within the appimage, which if exists, will be used to 'delta-update' the latest version, by downloading "only" the parts which have changed.

For those AppImages not supporting delta updates, you can still do
```bash
zap install zoom
```
to install the latest version of Zoom.

#### Upgrade
`zap` also supports updating all the apps together using `appimage-update`.

```bash
zap upgrade
```

### Configuration

It is possible to interactively configure `zap`. All you need to do is
```bash
zap init
```
And answer all the questions that would follow.

### Daemon

`zapd` is a Zap AppImage daemon which periodically checks for updates.

```bash
zap daemon --install
```
This will install a `systemd` service in the local (user) level, which will spawn `zap daemon` which auto-updates the AppImages.

To run the daemon (sync), do
```bash
zap daemon
```

### Search

Search the Zap AppImage catalog interactively:
```bash
zap search
```

### List Installed Apps

```bash
zap list
```

### Remove Apps

```bash
zap remove firefox
```

## Command Reference

Run `zap --help` or `zap <command> --help` for detailed usage.

### Global Flags

| Flag | Description |
|------|-------------|
| `--help`, `-h` | Show help |
| `--version`, `-v` | Show version |

### Install Flags

| Flag | Alias | Description |
|------|-------|-------------|
| `--from` | | Repository slug or direct URL to AppImage |
| `--github` | | Use `--from` as GitHub repository slug |
| `--executable` | | Name of the executable |
| `--select-first` | | Disable prompts, select first option |
| `--update` | `-u` | Update installed apps while updating metadata |
| `--silent` | `-q`, `--no-interactive` | Non-interactive mode, less logging |
| `--no-filter` | | Show all AppImages regardless of architecture |

### Update Flags

| Flag | Alias | Description |
|------|-------|-------------|
| `--executable` | | Executable name (unique identifier) |
| `--select-first` | | Disable prompts, select first option |
| `--with-au` | `--with-appimageupdate`, `--au` | Use AppImageUpdate for delta updates |
| `--force-remove` | | Force remove before updating |
| `--silent` | `-q`, `--no-interactive` | Non-interactive mode |
| `--no-filter` | | Show all AppImages regardless of architecture |

### List Flags

| Flag | Description |
|------|-------------|
| `--no-color` | Disable colored output |
| `--index` | Show full index paths |

### Daemon Flags

| Flag | Description |
|------|-------------|
| `--install` | Install systemd user service |

## Configuration

Configuration file: `~/.config/zap/v2/config.ini`

| Setting | Default | Description |
|---------|---------|-------------|
| `LocalStore` | `~/.local/share/zap/v2` | AppImage storage directory |
| `IconStore` | `~/.local/share/zap/v2/icons` | Icon storage |
| `IndexStore` | `~/.local/share/zap/v2/index` | AppImage metadata index |
| `ApplicationStore` | `~/.local/share/applications` | Desktop file directory |
| `Mirror` | `https://g.srev.in/get-appimage/%s/core.json` | Zap catalog URL template |
| `MirrorRoot` | `https://g.srev.in/get-appimage` | Zap catalog root |
| `Integrate` | `ask` | Desktop integration: `yes`, `no`, `ask` |
| `CustomIconTheme` | `false` | Use system icon theme |

Run `zap init` to configure interactively.

## Requirements

- Linux with glibc
- FUSE (for running AppImages)
- `xdg-desktop-menu`, `xdg-icon-resource` (for desktop integration)
- `systemd` (for daemon auto-updates)

## Architecture Support

| Architecture | GOARCH | Supported |
|--------------|--------|-----------|
| x86_64 | amd64 | ✅ |
| i386/i686 | 386 | ✅ |
| ARM 32-bit | arm | ✅ |
| ARM 64-bit | arm64 | ✅ |

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for development setup, testing, and contribution guidelines.

## Contributors

Thanks to all contributors! 🙏

<a href="https://github.com/srevinsaju/zap/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=srevinsaju/zap" />
</a>

## License

MIT License

Copyright (c) 2020-2023 Srevin Saju, and other zap contributors

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

---

**Links:**
- [Changelog](./CHANGELOG.md)
- [Contributing](./CONTRIBUTING.md)
- [Issues](https://github.com/srevinsaju/zap/issues)
- [Releases](https://github.com/srevinsaju/zap/releases)