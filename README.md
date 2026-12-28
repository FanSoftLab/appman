<div align="center">

<img src="assets/logo.svg" alt="" width="96" height="96">

# appman

**A command-line package manager for AppImages on Linux**

Install from the AppImage catalog, GitHub Releases, a URL or a local file.<br>
Update everything with one command.

[![Release](https://img.shields.io/github/v/release/FanSoftLab/appman)](https://github.com/FanSoftLab/appman/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/FanSoftLab/appman)](go.mod)
[![License](https://img.shields.io/github/license/FanSoftLab/appman)](LICENSE)

[Install](#install) · [Quick start](#quick-start) · [Commands](#commands) · [Configuration](#configuration) · [Documentation](docs/index.md) · [Changelog](CHANGELOG.md)

<img src="assets/screenshot-search.png" alt="Interactive search for the word editor: a list of catalog apps on the left, details of CP_Editor on the right" width="860">

</div>

## What appman does

An AppImage is one file that runs on most Linux distributions. You still have to download it, make it executable, add it to the menu and look for new versions. Appman does this for you:

- **Installs** the file to `~/.local/applications`, with a command in `~/.local/bin`, an icon and a menu entry.
- **Updates** all apps with `appman upgrade`, because it remembers where each app came from.
- **Finds** apps in the public AppImage catalog and in catalogs that you add.
- **Moves** your set of apps to another machine with `export` and `import`.
- **Removes** the file, the command and the menu entry together.

Appman runs as your user and needs no root access.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/master/install.sh | bash
```

The script downloads the latest release to `~/.local/bin` and tells you if that directory is not on your `PATH`. You can read [install.sh](install.sh) first. For all users, pipe it to `sudo bash -s -- --prefix /usr/local`.

**Requirements:** Linux on x86_64 or ARM64. Most AppImages also need FUSE 2, see [Troubleshooting](#troubleshooting).

<details>
<summary>Install without the script</summary>

```bash
mkdir -p ~/.local/bin
curl -fsSL -o ~/.local/bin/appman \
  https://github.com/FanSoftLab/appman/releases/latest/download/appman-linux-amd64   # or appman-linux-arm64
chmod +x ~/.local/bin/appman
appman version
```

</details>

<details>
<summary>Build from source</summary>

Requires Go 1.26 or newer.

```bash
git clone https://github.com/FanSoftLab/appman.git
cd appman
go build -o appman .
./install.sh --from ./appman
```

</details>

<details>
<summary>Uninstall</summary>

```bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/master/uninstall.sh | bash
```

This removes appman and asks before it deletes settings or AppImages. To delete everything without questions, use `bash -s -- -y --purge-all`.

</details>

## Quick start

```bash
appman search                                  # browse the catalog, press Enter to install
appman install --github --from usebruno/bruno  # install the latest GitHub release
appman list                                    # show installed apps
appman upgrade --dry-run                       # check for updates, download nothing
appman upgrade                                 # update all apps
appman remove bruno                            # uninstall
```

Other sources:

| Source | Command |
|---|---|
| AppImage catalog | `appman install <appname>` |
| GitHub Releases | `appman install --github --from owner/repo` |
| URL | `appman install --from https://example.com/App-x86_64.AppImage` |
| Local file | `appman install --from ~/Downloads/App-x86_64.AppImage` |

## Screenshots

<table>
  <tr>
    <td width="50%" valign="top"><code>appman upgrade --dry-run</code><br><br><img src="assets/screenshot-upgrade.png" alt="Update check for four apps: three have a new version, one is up to date"></td>
    <td width="50%" valign="top"><code>appman list</code><br><br><img src="assets/screenshot-list.png" alt="Table of installed apps with version, size and update date"></td>
  </tr>
  <tr>
    <td valign="top"><code>appman search CP_Editor</code><br><br><img src="assets/screenshot-app-card.png" alt="App card with version, size, file name, links and an install prompt"></td>
    <td valign="top"><code>appman history</code><br><br><img src="assets/screenshot-history.png" alt="Table of install and update events for all apps"></td>
  </tr>
</table>

<details>
<summary><code>appman --help</code></summary>

<img src="assets/screenshot-help.png" alt="Command overview in three groups: Apps, Discover and Maintenance" width="700">

</details>

## Commands

| Command | What it does |
|---|---|
| `install <appname>` | Install an app |
| `update <appname>` | Update one app |
| `upgrade` | Update all apps |
| `remove <appname>` | Uninstall an app |
| `list` | Show installed apps |
| `info <appname>` | Show file locations, source and versions of an app |
| `history [appname]` | Show install and update events |
| `search [query]` | Search the catalogs. Opens the interactive search without a query |
| `catalog` | Manage the official, personal and remote catalogs |
| `export [file]`, `import <file>` | Save the list of installed apps, install it on another machine |
| `repair [appname]` | Correct the stored source of an app so that updates work |
| `config` | Show or change settings |
| `daemon` | Update apps in the background |

`appman <command> --help` explains each command. The [command reference](docs/reference/commands.md) lists all flags.

### Useful install flags

| Flag | Effect |
|---|---|
| `--version <tag>` | Install this release instead of the latest |
| `--executable <name>` | Set the command name in `~/.local/bin` |
| `--no-integrate` | Do not add an icon and a menu entry |
| `--no-filter` | Also offer files for other CPU architectures |
| `--silent --select-first` | Ask no questions and take the first matching file. For scripts |

### How updates work

Appman asks the source of each app for its latest version: GitHub Releases or the catalog. `upgrade` checks the apps in parallel and downloads only those with a new version. If one app fails, the others continue.

The installed version stays in place until the new file is downloaded and checked. Appman compares the checksum when GitHub or the catalog has one, and refuses files for another CPU. Apps from a URL or a file are updated with the update information inside the AppImage, if it has any.

### Background updates

```bash
appman daemon --install           # create and start a systemd user service
systemctl --user status appmand   # check that it runs
```

The service updates your apps every hour and shows a desktop notification after an update. See [daemon setup](docs/tasks/daemon-setup.md).

### Move your apps to another machine

```bash
appman export apps.json            # old machine
appman import --yes apps.json      # new machine, same versions
appman import --latest apps.json   # new machine, newest versions
```

## Catalogs

`search` and `install <appname>` look in these catalogs, in this order:

1. `personal`: your own list of GitHub apps, stored on your disk.
2. Remote catalogs: JSON files from a URL, a GitHub repository or a local path. You can add several.
3. `official`: the public AppImage catalog.

```bash
appman catalog list                                  # show catalogs and their status
appman catalog personal add --slug usebruno/bruno    # add a GitHub app to your list
appman catalog add https://example.com/catalog.json  # add a remote catalog
appman catalog disable official                      # use only your own catalogs
```

See [Manage catalogs](docs/tasks/manage-catalogs.md) and the [catalog format](docs/catalog-format.md).

## Configuration

`appman config` shows the settings and `appman config --set key=value` changes one. They are stored in `~/.config/appman/config.json`.

| Key | Default | Meaning |
|---|---|---|
| `local_store` | `~/.local/applications` | Directory for AppImage files |
| `integrate` | `ask` | Add an icon and a menu entry: `yes`, `no` or `ask` |
| `github_token` | (empty) | GitHub token |
| `mirror_root` | `https://g.srev.in/get-appimage` | Address of the official catalog |
| `appimage_suffix` | ` (AppImage)` | Text after the app name in the menu |

**GitHub token.** Without a token, GitHub allows 60 API requests per hour. With many GitHub apps, set `GITHUB_TOKEN` (or `github_token`). For public repositories the token needs no scopes.

**Debugging.** The log is in `~/.config/appman/appman.log`. `APPMAN_DEBUG=1` also writes debug messages to the terminal. `APPMAN_CONFIG` selects another settings file.

## Troubleshooting

| Problem | What to do |
|---|---|
| An AppImage does not start | Install FUSE: `sudo apt install libfuse2` (Debian, Ubuntu), `sudo dnf install fuse-libs` (Fedora), `sudo pacman -S fuse2` (Arch) |
| `appman: command not found` | Add `~/.local/bin` to your `PATH` and open a new terminal |
| An app shows `failed` in `upgrade` | Read the error under the app. A `404` means that the repository moved or was deleted: fix the source with `appman repair --github --from owner/repo <appname>` |
| GitHub returns `403` | You reached the API limit. Set `GITHUB_TOKEN` |
| No icon or menu entry | Check that `xdg-utils` is installed, then reinstall with `appman install --update ...` |

More cases: [docs/troubleshooting](docs/troubleshooting/common-issues.md).

## Contributing

Bug reports and pull requests are welcome. [CONTRIBUTING.md](CONTRIBUTING.md) explains how to build and test appman, and the [documentation index](docs/index.md) links to the architecture and storage layout.

## Origin and license

Appman is a fork of [Zap](https://github.com/srevinsaju/zap) by [Srevin Saju](https://github.com/srevinsaju).

It is distributed under the [MIT License](LICENSE). Licenses of third-party libraries are in [LICENSES.md](LICENSES.md) and [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt).
