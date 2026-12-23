# Quick Start

## Goal
Configure appman and install your first AppImage in under 5 minutes.

## Prerequisites
- appman installed (see [Installation](installation.md))
- Linux with glibc
- FUSE library (`libfuse2` or `libfuse3`)
- `update-desktop-database` from `desktop-file-utils` (optional, for "Open with" menus)
- Internet access

## Procedure

### 1. Run Initial Configuration
```bash
appman config
```
Answer the prompts:
- **Catalog mirror** — Press Enter for default
- **Local store** — Press Enter for `~/.local/share/appman/v2`
- **Icon store** — Press Enter for default
- **Index store** — Press Enter for default
- **Application store** — Press Enter for `~/.local/share/applications`
- **Desktop integration** — Choose `ask` (default), `yes`, or `no`
- **Custom icon theme** — Press Enter for `false`

Configuration saves to `~/.config/appman/config.json`.

### 2. Install an AppImage from the Catalog
```bash
appman install firefox
```
- Select a version from the list
- Choose whether to integrate (create desktop entry, icon, symlink)

### 3. Run the Application
```bash
firefox
```
Or use the desktop menu / application launcher.

### 4. Update the Application
```bash
appman update firefox
```
Appman checks for updates and installs if available.

### 5. List Installed Applications
```bash
appman list
```
Shows name, version, size, and last updated date.

## Verification
- `firefox --version` matches installed version
- `appman list` shows firefox with correct version
- Desktop entry appears in application menu (if integrated)

## Next Steps
- [Search Catalog](../tasks/search-catalog.md) — Find more applications
- [Update All Apps](../tasks/update-appimages.md#upgrade-all-apps) — Bulk update
- [Export/Import](../tasks/export-import.md) — Backup your installed apps
- [Daemon Setup](../tasks/daemon-setup.md) — Enable automatic updates

## Troubleshooting
- **AppImage won't run** — Check FUSE: `fusermount -V`
- **Desktop integration missing** — Re-run install with integration, or check `~/.local/share/applications`
- **Permission errors** — Fix: `chmod -R u+rwX ~/.local/share/appman ~/.config/appman`