# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v2.3.0] - 2026-12-28

### Security
- Updates with embedded update information no longer use the zsync library. A `.zsync` file could write outside
  the store, and its checksum was not compared. Appman now downloads the full file over HTTPS and checks SHA-1
- Downloads are compared with the SHA-256 checksum from GitHub, or `source.sha256` of a catalog entry
- `install.sh` compares the binary with `checksums.txt` of the release
- `uninstall.sh --purge-data` deletes only files that appman installed, not the whole store directory. It also
  removes the command links, icon links and menu entries of these apps
- An AppImage no longer runs during an install without desktop integration

### Changed
- The official catalog asks GitHub first: most entries have no release data of their own
- `upgrade` shows "no check" for apps without a source or update information, not "up to date"
- `update --force-remove` keeps the old version until the new file is downloaded and checked

### Fixed
- Appman no longer selects an arm64 file on x86_64 when the x86_64 file has no architecture in its name, and
  refuses files for another CPU. `--no-filter` turns off this check
- An interrupted update no longer leaves a damaged AppImage
- `install --github` no longer repeats forever when the only release has no AppImage
- Actions in the menu entry, such as "New Window", start the installed app
- A catalog entry is installed under its `executable` name also when you type its display name
- Appman stops after the first GitHub rate limit error
- `install` and `repair` accept `-f` for `--from`, as the messages and the documentation say

### Removed
- The disabled `self-update` command code and the unused search index cache

## [v2.2.1] - 2026-12-23

### Changed
- `xdg-desktop-menu` is no longer necessary: appman writes the menu entry itself

### Fixed
- An installed app no longer becomes the default for its file types. `xdg-desktop-menu` added each app
  to `~/.local/share/applications/defaults.list`. Existing lines in that file stay
- `remove` deletes the menu entry also when the index does not name it, and keeps an entry with the same
  name that appman did not make
- `remove` reports files that it cannot delete and keeps the app in the list, so you can try again
- A failed install no longer leaves a menu entry behind

## [v2.2.0] - 2026-12-23

### Changed
- Replaced the `go-log` library, which has no license, with a small internal logger. Lines in
  `appman.log` have a new format
- Release files include `THIRD_PARTY_LICENSES.txt` with the full license texts of all libraries
- Terminal output: one visual style for all commands (section titles, dim headers and rules,
  hint lines with the next command). Shorter `appman --help`; details stay in `appman <command> --help`
- `upgrade`: status column (`up to date` / `updated` / `failed`) is aligned; apps sorted by name
- `info` and `catalog list` use the new layout; catalogs are listed in search order
- Interactive search: highlighted cursor row, word-wrapped preview, `Home`/`End`, `Ctrl+U` clears the query

### Removed
- Windows and macOS builds: AppImages run only on Linux. `build.sh` no longer has the `--os` option

### Security
- App names from catalogs, import files and the command line are checked. A name such as `../../.bashrc`
  could write outside the AppImage store
- Files extracted from an AppImage can no longer point outside it through symlinks
- `config.json` and `appman.log` are readable only by the owner. `config.json` can hold a GitHub token
- The GitHub token is sent only to GitHub over https, also after a redirect
- Redirects from https to http are refused; `http://` downloads show a warning
- Updated dependencies and the Go toolchain with known vulnerabilities

### Performance
- Search no longer scores apps that cannot match, and builds its index faster
- All requests share one connection pool; `upgrade` does not repeat the update check before a download
- `catalog personal refresh` queries GitHub in parallel
- `upgrade`: apps are checked in parallel (8 at a time), then only apps with an update are downloaded.
  Checking 23 apps: 12.7 s → 1.6 s. A failed check is now reported as `failed`, not `up to date`
- The catalog index (~1 MB) is cached in `~/.cache/appman` and revalidated with ETag after 10 minutes;
  search and `catalog list` work offline with the last copy. `catalog list`: 207 ms → 16 ms
- Search index builds 2× faster; `search --name`: 300 ms → 78 ms
- App card (`appman search <name>`) asks the catalog and GitHub at the same time: ~1 s → 0.33 s

### Fixed
- `uninstall.sh -y` without `--purge-*` deleted the configuration and all AppImages. Through `curl | bash`
  the script now asks on the terminal, and it refuses to delete a store path such as `$HOME`
- Flags after the app name were ignored: `appman remove firefox --yes`, `appman update firefox --force`
- `install --version` and `install --no-integrate` had no effect; `install --from URL` needed an app name
- Failed installs and updates leave the installed version untouched and remove their partial files
- Installing a file that is already in the store destroyed it
- Cleanup of temporary files deleted real apps with names such as `tempo.AppImage`
- `update` reported "up to date" when the update check failed
- Crashes: AppImage without update information, missing index directory
- One damaged index file no longer blocks `list`, `upgrade` and `export`
- Two apps with the same file name, or from the same GitHub repository, no longer replace each other
- A damaged personal catalog is no longer overwritten when an app is added
- `catalogs.json` was written to `~/.config` instead of `~/.config/appman`; it is moved automatically
- `daemon --install` always reported an error on the first run
- Stalled downloads stop after 60 seconds without data; Ctrl+C removes the partial file
- `import` uses the latest version when the pinned one is not available
- `~` works in config paths
- Apps whose file name differs from the app name (neovim: `nvim-linux-x86_64.appimage`) could not be updated
- Interactive search: the title line was scrolled off the screen
- Search: exact names rank first, and aliases such as `k8s`, `vs code` and `db` give results
- **Security:** text from catalogs, GitHub and server errors is cleaned before it reaches the terminal.
  A remote catalog could embed escape sequences that rewrite the screen, set the clipboard (OSC 52)
  or hide a link target (OSC 8). Release and asset names in install prompts are cleaned too.
- `upgrade --dry-run` downloaded and installed updates; it now only checks and reports
  `available` / `up to date` / `failed`, without downloading
- Misaligned table columns: colored text was measured with its ANSI codes
- Interactive search: preview and footer lines no longer wrap and push the frame off screen
- `upgrade`: the "checking" row is no longer erased over AppImageUpdate output

## [v2.1.0] - 2026-11-17

### Added
- **Application catalogs**: official (AppImage index), personal (local), and remote (URL / GitHub / file)
  - `appman catalog list|enable|disable|add|remove|update|edit|move|priority|import`
  - `appman catalog personal …` and `appman catalog apps …` (add / remove / edit entries)
  - Personal entry fields: summary, categories, homepage, maintainer, notes, version, slug
- **Export / import** of installed apps (`appman export` / `appman import`, pinned or `--latest`)
- **`appman info`** and **`appman history`** (per-app and global)
- Interactive **search** UI with preview panel, category filter, install from results
- JSON configuration (`~/.config/appman/config.json`)
- [`LICENSES.md`](./LICENSES.md) — third-party library attributions
- Safer GitHub install when a release has no `.AppImage` assets (no panic)
- Update/upgrade safety: soft-fail desktop extraction; progress-bar newlines; GitHub API timeouts

### Changed
- Main config format: **INI → JSON** (no automatic migration from `config.ini`)
- `update <appname>` updates a single app; `upgrade` updates all
- Config path: `~/.config/appman/` (no `v2` suffix)
- Default data directory: `~/.local/applications`

### Fixed
- Empty asset list panic after choosing a GitHub release without AppImages
- Config key normalization (`AppImageSuffix` / `appimage_suffix`)
- Treating `--github` as a download URL when flags are mis-ordered
- Various search UI and install-from-search issues

## [v2-continuous] - 2024-01-15

### Added
- Continuous release builds via GitHub Actions
- AppImage delta updates using appimage-update
- Interactive fuzzy search for AppImage catalog
- Systemd user service for automatic updates (appmand)
- Support for custom icon themes
- Desktop integration with xdg-desktop-menu

### Changed
- Migrated from Python (v1) to Go implementation
- AppImage index stored as JSON per application

### Fixed
- Handling of AppImages without embedded update information
- Symlink conflicts in ~/.local/bin
- Architecture filtering for asset selection
