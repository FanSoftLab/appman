<div align="center">

<img src="assets/logo.svg" alt="" width="96" height="96">

# appman

**A command-line package manager for AppImages on Linux.**<br>
Install from the AppImage catalog, GitHub Releases, a URL or a local file. Update everything with one command.

[![Release](https://img.shields.io/github/v/release/FanSoftLab/appman)](https://github.com/FanSoftLab/appman/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/FanSoftLab/appman)](go.mod)
[![License](https://img.shields.io/github/license/FanSoftLab/appman)](LICENSE)

[Install](#install) · [Quick start](#quick-start) · [Commands](#commands) · [Documentation](docs/index.md) · [Changelog](CHANGELOG.md)

<img src="assets/appman-2.png" alt="Interactive search: a list of catalog apps on the left, details of the selected app on the right" width="860">

</div>

## What appman does

An AppImage is a single file that runs on most Linux distributions. Appman takes care of the parts around that file:

- downloads the AppImage and keeps it in one directory (`~/.local/applications`);
- adds a command in `~/.local/bin`, an icon and a menu entry;
- remembers where each app came from, so `appman upgrade` can update all of them later;
- removes the file, the command and the menu entry with `appman remove`.

Sources it installs from:

| Source | Example |
|---|---|
| AppImage catalog | `appman install <appname>` |
| GitHub Releases | `appman install --github --from usebruno/bruno` |
| Direct URL | `appman install --from https://example.com/App-x86_64.AppImage` |
| Local file | `appman install --from ~/Downloads/App-x86_64.AppImage` |

## Install

The release binary is built for Linux x86_64. To run AppImages, the system needs FUSE (`libfuse2` on most distributions).

```bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/master/install.sh | bash
```

The script downloads the latest release for your CPU, puts `appman` in `~/.local/bin` and tells you if that directory is not on your `PATH`. Read [install.sh](install.sh) before you pipe it to a shell. To install for all users, add `--prefix /usr/local` and run `bash` with `sudo`.

<details>
<summary>Install without the script</summary>

```bash
mkdir -p ~/.local/bin
curl -fsSL -o ~/.local/bin/appman \
  https://github.com/FanSoftLab/appman/releases/latest/download/appman-linux-amd64
chmod +x ~/.local/bin/appman
appman version
```

</details>

<details>
<summary>Build from source (other architectures)</summary>

Requires Go 1.26 or newer.

```bash
git clone https://github.com/FanSoftLab/appman.git
cd appman
go build -o appman .
./install.sh --from ./appman
```

For another CPU, set `GOARCH` (for example `GOARCH=arm64 go build -o appman .`). Only the x86_64 binary is published on the Releases page.

</details>

<details>
<summary>Uninstall</summary>

```bash
curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/master/uninstall.sh | bash
```

This removes the `appman` binary. Your installed AppImages and settings stay. Add `-s -- -y --purge-config` to also delete `~/.config/appman`, or `-s -- -y --purge-all` to delete the AppImages too.

</details>

## Quick start

```bash
appman search                                  # browse the catalog, Enter installs the selected app
appman install <appname>                       # install by catalog name
appman install --github --from usebruno/bruno  # install the latest release from GitHub
appman list                                    # what is installed
appman upgrade --dry-run                       # which apps have an update (downloads nothing)
appman upgrade                                 # update all apps
```

If `install` cannot find an app, look up its exact catalog name with `appman search <word>`.

## Screenshots

<table>
  <tr>
    <td width="50%"><img src="assets/appman-4.png" alt="appman list: installed apps with version, size and update date"></td>
    <td width="50%"><img src="assets/appman-6.png" alt="appman upgrade --dry-run: each app marked up to date or failed, with a summary line"></td>
  </tr>
  <tr>
    <td align="center"><code>appman list</code></td>
    <td align="center"><code>appman upgrade --dry-run</code></td>
  </tr>
  <tr>
    <td><img src="assets/appman-3.png" alt="App card for antares: version, size, asset, links and an install prompt"></td>
    <td><img src="assets/appman-5.png" alt="appman info bruno: version, file locations, source and update history"></td>
  </tr>
  <tr>
    <td align="center"><code>appman search antares</code></td>
    <td align="center"><code>appman info bruno</code></td>
  </tr>
  <tr>
    <td colspan="2"><img src="assets/appman-1.png" alt="appman --help: commands grouped into Apps, Discover and Maintenance"></td>
  </tr>
  <tr>
    <td colspan="2" align="center"><code>appman --help</code></td>
  </tr>
</table>

## Commands

| Command | What it does |
|---|---|
| `install <appname>` | Install an app. Add `--github --from owner/repo` or `--from <url-or-file>` for other sources |
| `update <appname>` | Update one app |
| `upgrade` | Update all apps. `--dry-run` only reports what has an update |
| `remove <appname>` | Delete the app, its command and its menu entry |
| `list` | Show installed apps with version, size and update date |
| `info <appname>` | Show file locations, source and update history of one app |
| `history [appname]` | Show install and update events |
| `search [query]` | Search the catalogs. Without a query it opens the interactive search |
| `catalog` | Turn catalogs on or off, add remote catalogs, edit your personal catalog |
| `export [file]` / `import <file>` | Save the list of installed apps, install it again on another machine |
| `repair [appname]` | Fix the stored source of an app so that updates work |
| `config` | Show settings. `--set key=value` changes one |
| `daemon --install` | Check for updates in the background (systemd user service) |

Every command has its own help: `appman <command> --help`. The full list of flags is in [docs/reference/commands.md](docs/reference/commands.md).

### Install options

| Flag | Effect |
|---|---|
| `--github --from owner/repo` | Install from the releases of a GitHub repository |
| `--from <url-or-path>` | Install from an `https://` URL, a local path or a `file://` URI |
| `--executable <name>` | Name of the command in `~/.local/bin` |
| `--version <tag>` | Install a specific release instead of the latest |
| `--select-first` | Take the latest release and the first matching file without asking |
| `--silent`, `-q` | Ask no questions (for scripts) |
| `--no-filter` | Also show files built for other CPU architectures |
| `--no-integrate` | Do not add an icon and a menu entry |

### How updates work

`appman update` uses the update information inside the AppImage (zsync) when the file has it. Otherwise it asks the source the app came from: the catalog or GitHub Releases.

`appman upgrade` checks all apps in parallel, then downloads only the apps that have a new version. If one app fails, the others continue. The old file stays in place until the new one passes a check, and a missing menu entry does not remove the app.

## Catalogs

A catalog is a list of apps that `search` and `install <appname>` use. Appman knows three kinds:

| Catalog | What it is |
|---|---|
| `personal` | Your own list of GitHub apps, stored on your disk |
| remote | A JSON catalog from a URL, a GitHub repository or a file. You can add any number |
| `official` | The public AppImage catalog from the mirror in your settings |

When two catalogs have an app with the same name, appman searches them in this order: personal, remotes in list order, official. `appman catalog list` shows the order and the status of each catalog.

```bash
appman catalog personal add --slug usebruno/bruno   # add a GitHub app to your personal catalog
appman catalog add https://example.com/catalog.json # add a remote catalog
appman catalog disable official                     # search only your own catalogs
```

Installing with `--github` or `--from` works with every catalog turned off. See [docs/tasks/manage-catalogs.md](docs/tasks/manage-catalogs.md) for all catalog commands.

## Configuration

Settings are in `~/.config/appman/config.json`. Show them with `appman config` and change one with `appman config --set key=value`.

| Key | Default | Meaning |
|---|---|---|
| `local_store` | `~/.local/applications` | Directory for AppImage files |
| `integrate` | `ask` | Add an icon and a menu entry: `yes`, `no` or `ask` |
| `github_token` | (empty) | GitHub token, see below |
| `mirror_root` | `https://g.srev.in/get-appimage` | Address of the official catalog |
| `appimage_suffix` | ` (AppImage)` | Text added to the name in the application menu |

| Environment variable | Effect |
|---|---|
| `GITHUB_TOKEN`, `GH_TOKEN`, `APPMAN_GITHUB_TOKEN` | GitHub token. Overrides `github_token` from the settings |
| `APPMAN_CONFIG` | Path to another settings file |
| `APPMAN_DEBUG=1` | Write the debug log to the terminal as well |

Without a token, GitHub allows about 60 API requests per hour. That is enough for a few installs, but `upgrade` with many GitHub apps or `catalog personal refresh` can reach the limit. A classic token with the `public_repo` scope is enough.

Appman keeps a copy of the catalog index in `~/.cache/appman` and checks it for changes every 10 minutes. Search works offline with the last copy. Logs are in `~/.config/appman/appman.log`.

## Background updates

```bash
appman daemon --install           # create and start the systemd user service
systemctl --user status appmand   # check that it runs
journalctl --user -u appmand -f   # follow its log
```

The service runs `appman upgrade` once an hour, waits for a network connection first, and shows a desktop notification when it updated something. `appman daemon` without `--install` runs the same loop in the terminal until you press Ctrl+C.

<details>
<summary>Use in scripts and CI</summary>

Add `--silent --select-first` so that appman asks no questions:

```bash
appman install --github --from usebruno/bruno --silent --select-first
appman update bruno --silent
appman upgrade
```

Move your apps to another machine:

```bash
appman export apps.json            # on the old machine
appman import apps.json --yes      # on the new machine: the versions from the file
appman import apps.json --latest   # or the newest versions
```

</details>

## Troubleshooting

| Problem | What to do |
|---|---|
| An AppImage does not start | Install FUSE: `sudo apt install libfuse2` (Debian, Ubuntu), `sudo dnf install fuse-libs` (Fedora), `sudo pacman -S fuse2` (Arch) |
| `appman: command not found` | Add `~/.local/bin` to your `PATH` and open a new terminal |
| An app shows `failed` in `upgrade` | Read the error under the app. A `404` means that the repository moved or was deleted: fix the source with `appman repair <appname> --github --from owner/repo` |
| GitHub returns `403` | You reached the API limit. Set `GITHUB_TOKEN` |
| No icon or menu entry | Check that `xdg-utils` is installed, then reinstall with `appman install --update ...` |

More cases: [docs/troubleshooting](docs/troubleshooting/common-issues.md).

## Documentation

| Section | Contents |
|---|---|
| [Getting started](docs/getting-started/installation.md) | Installation, first steps, configuration |
| [Tasks](docs/tasks/install-appimages.md) | Install, update, search, catalogs, export and import, daemon, repair |
| [Concepts](docs/concepts/catalogs.md) | Catalogs, storage layout, versioning, architecture |
| [Reference](docs/reference/commands.md) | All commands, flags and settings |
| [Contributing](CONTRIBUTING.md) | Build, test and send changes |

## Origin and license

Appman is a fork of [Zap](https://github.com/srevinsaju/zap) by [Srevin Saju](https://github.com/srevinsaju). It keeps Zap's idea and continues the work with catalogs, export and import, history and a new terminal interface.

Appman is distributed under the [MIT License](LICENSE). The original Zap copyright notice is kept in that file. Licenses of third-party libraries are listed in [LICENSES.md](LICENSES.md).

<a href="https://github.com/FanSoftLab/appman/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=FanSoftLab/appman" alt="Contributors">
</a>
