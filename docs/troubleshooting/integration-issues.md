# Integration Issues

## Desktop Entry Not Created

**Symptom:** Application doesn't appear in application menu/launcher.

**Causes:**
- `integrate` config set to `no`
- xdg tools not installed
- Permission issues on `~/.local/share/applications`

**Fixes:**
1. Check integrate setting:
   ```bash
   appman config --show | grep integrate
   ```
2. Enable integration:
   ```bash
   appman config --set integrate=yes
   ```
3. Install xdg tools:
   ```bash
   # Ubuntu/Debian
   sudo apt install xdg-utils
   # Fedora
   sudo dnf install xdg-utils
   # Arch
   sudo pacman -S xdg-utils
   ```
4. Fix permissions:
   ```bash
   chmod -R u+rwX ~/.local/share/applications
   ```

## Icon Missing in Menu

**Symptom:** Generic icon shown instead of app icon.

**Causes:**
- Icon extraction failed
- Desktop entry references wrong icon path

**Fixes:**
1. Re-run integration:
   ```bash
   appman install --from ~/.local/share/appman/v2/app/app.AppImage app
   ```
2. Verify icon exists:
   ```bash
   ls -la ~/.local/share/appman/v2/app/app.png
   ```

## Symlink Not Created

**Symptom:** Command not found after install.

**Causes:**
- `~/.local/bin` not in PATH
- Permission denied on `~/.local/bin`

**Fixes:**
1. Add to PATH (in `.bashrc` or `.zshrc`):
   ```bash
   export PATH="$HOME/.local/bin:$PATH"
   ```
2. Fix permissions:
   ```bash
   chmod u+rwx ~/.local/bin
   ```

## Desktop Integration Prompt Not Shown

**Symptom:** No prompt asking about integration when `integrate=ask`.

**Cause:** Running in non-interactive mode (`--silent` or piped input).

**Fix:** Run without `--silent` or set `integrate=yes` in config.