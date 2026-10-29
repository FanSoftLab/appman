# Install AppImages

## Goal
Install an AppImage from the catalog, GitHub Releases, a direct URL, or a local file.

## Prerequisites
- appman installed and configured
- FUSE library (`libfuse2` or `libfuse3`)
- Internet access (for catalog, GitHub, URL sources)
- Write access to `~/.local/bin` (or custom binary directory)

## Sources

### 1. Official Catalog (Default)
Install by short name from the community AppImage index.

```bash
appman install firefox
```
- Prompts for version selection
- Prompts for desktop integration (if config `integrate=ask`)

**Non-interactive:**
```bash
appman install firefox --select-first --silent
```

**Specific version:**
```bash
appman install firefox --version 120.0
```

**Without desktop integration:**
```bash
appman install firefox --no-integrate
```

### 2. GitHub Releases
Install from a GitHub repository that publishes `.AppImage` assets.

```bash
appman install --github --from usebruno/bruno bruno
```
- `--github` — treats `--from` as `owner/repo`
- `--from` — GitHub repository slug
- `bruno` (argument) — local executable name (optional; defaults to repo name)

**Options:**
| Flag | Description |
|------|-------------|
| `--executable NAME` | Override binary name |
| `--select-first` | Auto-pick latest release and matching asset |
| `--silent`, `-q` | No interactive prompts |
| `--pre` | Allow pre-release versions |

**Examples:**
```bash
# Interactive: choose release and asset
appman install --github --from usebruno/bruno bruno

# Defaults to repo name
appman install --github --from usebruno/bruno

# Non-interactive (CI/scripts)
appman install --github --from usebruno/bruno bruno --select-first --silent

# Override executable name
appman install --github --from appimage/AppImageKit appimagetool --executable appimagetool
```

### 3. Direct URL
Install from an HTTPS URL pointing to an `.AppImage` file.

```bash
appman install --from https://example.com/App-x86_64.AppImage
appman install --from https://example.com/App-x86_64.AppImage --executable myapp
```
Without `--executable`, the name derives from the file basename.

### 4. Local File
Install from an already-downloaded AppImage.

```bash
appman install --from ./App-x86_64.AppImage
appman install --from /home/user/Downloads/App-x86_64.AppImage --executable myapp
appman install --from ~/Downloads/App-x86_64.AppImage --executable myapp
```
Relative and absolute paths accepted; converted to `file://` internally.

### 5. File URI (Explicit)
```bash
appman install --from file:///path/to/App.AppImage
appman install --from file:///path/to/App.AppImage --executable myapp
```
Use absolute path after `file://` (three slashes: `file://` + `/path/...`).

## What Gets Created
- AppImage file in local store (`~/.local/share/appman/v2/<name>/<name>.AppImage`)
- Symlink: `~/.local/bin/<executable>` → AppImage
- Icon: `~/.local/share/appman/v2/icons/<name>.png` (extracted)
- Desktop entry: `~/.local/share/applications/appman-<name>.desktop` (if integrated)
- Metadata: `~/.local/share/appman/v2/index/<name>.json`

## Verification
```bash
# Run the app
<executable> --version

# Check installation
appman list
appman info <executable>
```

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| "App name is required" | No argument and not GitHub | Provide app name or use `--github --from owner/repo` |
| "No releases found" | No matching architecture | Try `--no-filter` to see all architectures |
| "Permission denied" | No write access to `~/.local/bin` | Fix PATH or use `sudo` for system install |
| "FUSE not found" | Missing `libfuse2`/`libfuse3` | Install FUSE (see [Requirements](../reference/commands.md#requirements)) |
| Download fails | Network / mirror issue | Check connection, try different mirror |

## Common Flags

| Flag | Alias | Description |
|------|-------|-------------|
| `--from` | | GitHub slug, HTTPS URL, local path, or `file://` URI |
| `--github` | | Treat `--from` as GitHub `owner/repo` |
| `--executable` | | Binary name in `~/.local/bin` |
| `--select-first` | | Auto-pick first option (non-interactive) |
| `--silent`, `-q`, `--no-interactive` | | Non-interactive mode |
| `--no-filter` | | Show all architectures |
| `--update`, `-u` | | Reinstall if already installed |
| `--version` | | Specific version to install |
| `--no-integrate` | | Skip desktop integration |