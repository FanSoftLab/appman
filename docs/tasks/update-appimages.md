# Update AppImages

## Goal
Update installed AppImages to newer versions.

## Prerequisites
- AppImage installed via appman
- Internet access
- Write access to appman data directory

## Update Single App

### Basic Update
```bash
appman update firefox
```
- Uses embedded update info (zsync/AppImageUpdate) when available
- Falls back to original source (catalog or GitHub)
- Prompts for confirmation if interactive

### Non-Interactive Update
```bash
appman update firefox --silent --select-first
```
- No prompts
- Auto-selects first matching release/asset

### Force Update (Reinstall Same Version)
```bash
appman update firefox --force
```
Reinstalls even if version tag appears identical.

### Allow Pre-Releases (GitHub Only)
```bash
appman update firefox --pre
```
Includes pre-release versions from GitHub.

### Skip AppImageUpdate (zsync)
```bash
appman update firefox --no-au
```
Uses source (GitHub/catalog) only, ignores embedded `.upd_info`.

### Force Remove Before Update
```bash
appman update firefox --force-remove
```
Removes old package completely before installing new one.
- If reinstall fails, metadata is restored when possible
- Shows clear recovery message

### Use AppImageUpdate (zsync Delta)
```bash
appman update firefox --with-au
```
Forces zsync delta update when `.upd_info` exists.

### Specify Executable Name
```bash
appman update firefox --executable firefox
```
Required if executable name differs from app name.

## Upgrade All Apps

### Update All Installed Apps
```bash
appman upgrade
```
- Non-interactive (like `apt upgrade`)
- Updates every installed AppImage
- Failure for one app does not stop others

### Dry Run (Check Only)
```bash
appman upgrade --dry-run
appman upgrade --check
appman upgrade -n
```
Reports which apps have updates without downloading or installing.

## Update Strategies

| Strategy | When Used | Description |
|----------|-----------|-------------|
| AppImageUpdate (zsync) | `.upd_info` exists in AppImage | Delta download, fastest |
| GitHub Releases | Installed from GitHub | Fetches latest release, compares versions |
| Catalog | Installed from catalog | Queries catalog for latest version |

Version comparison uses semantic versioning when possible; otherwise falls back to release dates.

## Safety Guarantees

1. **Old binary preserved** — Not removed until new binary verified (ELF check)
2. **Desktop integration best-effort** — Missing `.desktop` files no longer remove the app
3. **Asset selection** — Prefers same app name/previous asset to avoid wrong binary from multi-AppImage releases
4. **Metadata restoration** — On `--force-remove` failure, index metadata restored when possible

## Verification
```bash
# Check new version
appman info firefox

# Run app
firefox --version

# List all
appman list
```

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| "App name is required" | No argument provided | Run `appman update <appname>` |
| "Already up to date" | No newer version | Use `--force` to reinstall anyway |
| "No candidate found" | No matching release/architecture | Try `--no-filter` or check source |
| "GitHub rate limit" | Unauthenticated API limit | Set `GITHUB_TOKEN` (see [Configuration](../getting-started/configuration.md)) |
| Update fails, app broken | Download corrupted / verify failed | Reinstall: `appman install firefox --update` |
| `--force-remove` fails, app gone | Reinstall failed after removal | Run `appman install <name>` (metadata may be restored) |

## Common Flags

| Flag | Alias | Description |
|------|-------|-------------|
| `--executable` | | Executable name (unique identifier) |
| `--select-first` | | Auto-select first release/asset |
| `--with-au`, `--with-appimageupdate`, `--au` | | Force AppImageUpdate/zsync |
| `--no-au` | | Skip zsync; use source only |
| `--force` | | Reinstall even if version looks same |
| `--pre` | | Allow GitHub pre-releases |
| `--force-remove` | | Remove old package before install |
| `--silent`, `-q`, `--no-interactive` | | Non-interactive, less output |
| `--no-filter` | | Show all architectures |

## Related
- [Repair Metadata](repair-metadata.md) — Fix broken update sources
- [Daemon Setup](daemon-setup.md) — Automatic background updates