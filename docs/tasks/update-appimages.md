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
- Asks the source of the app: GitHub or the catalog
- Uses the update information inside the AppImage for apps from a URL or a file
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

### Ignore Embedded Update Information
```bash
appman update firefox --no-au
```
Asks only the source (GitHub/catalog) and ignores `.upd_info`.

### Reinstall Like New
```bash
appman update firefox --force-remove
```
Replaces the app and resets its source, history and install date.
- The old version stays until the new file is downloaded and checked

### Use Embedded Update Information First
```bash
appman update firefox --with-au
```
Uses `.upd_info` before the source. It can point to another channel, such as pre-releases.

Appman supports the `zsync` and `gh-releases-zsync` types over HTTPS. It reads the address and the SHA-1 checksum from the `.zsync` file and downloads the full AppImage.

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
| Embedded update information | Installed from a URL or a file, or with `--with-au` | Reads the `.zsync` file, compares SHA-1 checksums |
| GitHub Releases | Installed from GitHub | Fetches latest release, compares versions |
| Catalog | Installed from catalog | Queries catalog for latest version |

Version comparison uses semantic versioning when possible; otherwise falls back to release dates.

## Safety Guarantees

1. **Old binary preserved** — Not removed until the new file passes the checks: checksum (when the source has one), ELF format, CPU architecture
2. **Desktop integration best-effort** — Missing `.desktop` files no longer remove the app
3. **Asset selection** — Prefers same app name/previous asset to avoid wrong binary from multi-AppImage releases
4. **No gap** — A failed update, also with `--force-remove`, keeps the installed version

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
| "checksum mismatch" | The download is damaged or was changed | Try again. If the error stays, report it to the app developer |
| "the file is for aarch64…" | The file is for another CPU | Select another file, or use `--no-filter` |

## Common Flags

| Flag | Alias | Description |
|------|-------|-------------|
| `--executable` | | Executable name (unique identifier) |
| `--select-first` | | Auto-select first release/asset |
| `--with-au`, `--with-appimageupdate`, `--au` | | Use the update information inside the AppImage first |
| `--no-au` | | Ignore the update information inside the AppImage |
| `--force` | | Reinstall even if version looks same |
| `--pre` | | Allow GitHub pre-releases |
| `--force-remove` | | Install like new: reset the source, history and install date |
| `--silent`, `-q`, `--no-interactive` | | Non-interactive, less output |
| `--no-filter` | | Show all architectures |

## Related
- [Repair Metadata](repair-metadata.md) — Fix broken update sources
- [Daemon Setup](daemon-setup.md) — Automatic background updates