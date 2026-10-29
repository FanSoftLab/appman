# Terminology Glossary

## Purpose
Single source of truth for all terms used in appman documentation, CLI help, error messages, and UI. One concept = one term.

## Core Terms

| Preferred Term | Definition | Disallowed Alternatives | Context |
|----------------|------------|------------------------|---------|
| **appman** | The package manager CLI tool | appman, AppMan, app-manager | All |
| **AppImage** | A self-contained application bundle (upstream format) | appimage, app-image, Appimage | All |
| **application** | An installed AppImage managed by appman | app, package, program | User-facing |
| **catalog** | A source of application metadata for search and install by name | index, registry, repository, source | All |
| **official catalog** | Built-in remote catalog (community AppImage index) | default catalog, main catalog, upstream catalog | All |
| **personal catalog** | User's local catalog of GitHub-sourced apps | local catalog, user catalog, my catalog | All |
| **remote catalog** | Additional catalog from HTTP, GitHub, or local file | external catalog, third-party catalog | All |
| **install** | Download AppImage, integrate, create symlink, save metadata | setup, deploy, add | All |
| **update** | Replace installed AppImage with newer version | upgrade (for single app), refresh | All |
| **upgrade** | Update all installed applications at once | bulk update, update all | All |
| **remove** | Delete AppImage, metadata, integration, symlink | uninstall, delete, purge | All |
| **integrate** | Create .desktop file, icon, symlink in ~/.local/bin | register, link, install-desktop | All |
| **desktop integration** | The process of creating .desktop file and icon | integration, desktop entry creation | All |
| **source** | Where an AppImage came from (catalog, GitHub, URL) | origin, provider, channel | All |
| **GitHub source** | Installed from GitHub Releases | github, gh | All |
| **catalog source** | Installed from AppImage catalog | appimage.index, catalog | All |
| **direct URL source** | Installed from direct URL or local file | url, direct, file | All |
| **executable name** | Unique identifier; symlink name in ~/.local/bin | app name, binary name, command name | All |
| **version** | Release version of an AppImage | release, tag | All |
| **metadata** | Per-app JSON index file with version, source, history | index, profile, record | All |
| **daemon** | Background update checker (appmand) | appmand, background service, updater | All |
| **systemd user service** | systemd unit for automatic daemon runs | user service, systemd timer | All |
| **export** | Write installed apps list to JSON manifest | backup, dump | All |
| **import** | Install apps from export manifest | restore, load | All |
| **repair** | Fix source metadata for automatic updates | fix, mend | All |
| **search** | Query catalog for applications | find, lookup | All |
| **interactive search** | TUI-based fuzzy finder | TUI search, fuzzy search | All |
| **non-interactive search** | Query with text output | CLI search, batch search | All |

## Configuration Terms

| Preferred Term | Definition | Disallowed Alternatives | Context |
|----------------|------------|------------------------|---------|
| **configuration file** | ~/.config/appman/config.json | config, settings file | All |
| **catalog settings file** | ~/.config/appman/catalogs.json | catalog config, catalogs file | All |
| **local store** | Directory for AppImage files (~/.local/share/appman/v2) | appimage directory, data dir, store | Config, CLI |
| **icon store** | Directory for extracted icons | icon dir, icon cache | Config |
| **index store** | Directory for per-app metadata JSON | metadata dir, index dir | Config |
| **application store** | Directory for .desktop files (~/.local/share/applications) | desktop dir, applications dir | Config |
| **mirror URL** | Catalog URL template with %s placeholder | mirror, catalog URL | Config |
| **mirror root** | Base URL of catalog (without app name) | mirrorroot, catalog root | Config |

## UI & Output Terms

| Preferred Term | Definition | Disallowed Alternatives | Context |
|----------------|------------|------------------------|---------|
| **prompt** | Interactive question requiring user input | question, input request | CLI |
| **confirmation** | Yes/no prompt with default No | confirm, ask | CLI |
| **flag** | Command-line option (--flag, -f) | option, switch, argument | CLI |
| **argument** | Positional command parameter | param, value | CLI |
| **subcommand** | Command under a parent (catalog add) | sub-command, child command | CLI |
| **silent mode** | Non-interactive, reduced output (--silent, -q) | quiet mode, non-interactive | CLI |
| **dry run** | Check only, no changes (--dry-run, --check) | check mode, simulation | CLI |
| **force** | Override safety checks (--force, --force-remove) | override | CLI |

## Error & Status Terms

| Preferred Term | Definition | Disallowed Alternatives | Context |
|----------------|------------|------------------------|---------|
| **error** | Operation failed; user action may help | failure, problem | Errors |
| **warning** | Non-fatal issue; operation continues | caution, notice | Warnings |
| **info** | Informational message | hint, message | Info |
| **success** | Operation completed | done, finished | Success |
| **interrupt** | User cancelled (Ctrl+C, Esc) | cancel, abort | Errors |
| **timeout** | Operation exceeded time limit | timed out | Errors |
| **not found** | Resource does not exist | missing, absent | Errors |
| **already installed** | App exists with same executable name | duplicate, exists | Errors |
| **up to date** | No newer version available | current, latest | Status |

## Architecture Terms

| Preferred Term | Definition | Disallowed Alternatives | Context |
|----------------|------------|------------------------|---------|
| **package** | Go package (code organization) | module, component | Code |
| **command handler** | Function that executes a CLI command | action, callback, wrapper | Code |
| **CLI context** | urfave/cli Context object | context, ctx | Code |
| **configuration struct** | Loaded config (config.Store) | config object, settings | Code |
| **index file** | Per-app JSON metadata | metadata file, .json | Code |

## Version Terms

| Preferred Term | Definition | Disallowed Alternatives | Context |
|----------------|------------|------------------------|---------|
| **appman version** | appman binary version (semver) | appman release, build version | All |
| **AppImage version** | Version of installed AppImage | app version, release version | All |
| **build version** | Embedded at compile time (git tag/commit) | build, compile version | Code |
| **continuous build** | Rolling build from main branch | nightly, dev build | All |

## Categorization Terms

| Preferred Term | Definition | Disallowed Alternatives | Context |
|----------------|------------|------------------------|---------|
| **category** | Classification tag (Network, Office, Utility) | tag, group, type | Catalog |
| **slug** | GitHub owner/repo identifier | repo, github slug | Catalog, GitHub |

## File Path Terms

| Preferred Term | Definition | Disallowed Alternatives | Context |
|----------------|------------|------------------------|---------|
| **config directory** | ~/.config/appman | config dir, configuration folder | All |
| **data directory** | ~/.local/share/appman/v2 | data dir, appman data | All |
| **binary directory** | ~/.local/bin (symlinks) | bin dir, PATH directory | All |

## Rules for Use

1. **Always use preferred term** — Never use disallowed alternatives in new/edited content
2. **Consistency across artifacts** — Same term in README, docs, CLI help, errors, code comments
3. **First use** — No need to define common terms (AppImage, GitHub, JSON, CLI)
4. **Capitalization** — AppImage (capital A, capital I), appman (lowercase), GitHub (capital G, capital H)
5. **Plurals** — catalogs, AppImages, applications, remotes, sources, versions

## Migration Notes

| Old Term (in current codebase) | New Term | Files to Update |
|-------------------------------|----------|----------------|
| index (as catalog) | catalog | README.md, docs/*, main.go, cli.go |
| app (as installed unit) | application | README.md, docs/*, cli.go |
| upgrade (single app) | update | main.go, cli.go |
| origin (as source) | source | catalog-format.md, export-format.md |
| appname | executable name | main.go, cli.go, types/ |