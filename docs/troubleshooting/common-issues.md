# Common Issues

## AppImage Won't Run

**Symptom:** Application doesn't start or shows error.

**Checks:**
1. Verify FUSE is installed: `fusermount -V`
2. Make sure AppImage is executable: `chmod +x ~/.local/share/appman/v2/app/app.AppImage`
3. Run with verbose output: `~/.local/share/appman/v2/app/app.AppImage --verbose`

## Desktop Integration Not Working

**Symptom:** No desktop entry, icon missing, or app not in menu.

**Checks:**
1. Re-run integration manually:
   ```bash
   appman install --from ~/.local/share/appman/v2/app/app.AppImage app
   ```
2. Check xdg tools are installed:
   ```bash
   which xdg-desktop-menu xdg-icon-resource
   ```

## Permission Issues

**Symptom:** "Permission denied" errors.

**Fix:**
```bash
chmod -R u+rwX ~/.local/share/appman
chmod -R u+rwX ~/.config/appman
```

## Clear Cache and Rebuild Index

**Symptom:** Search not finding apps, stale data.

**Fix:**
```bash
rm -rf ~/.local/share/appman/v2/index
appman search  # Will rebuild index
```

## GitHub Rate Limit

**Symptom:** API requests fail with 403.

**Fix:** Set GitHub token:
```bash
export GITHUB_TOKEN=ghp_your_token_here
# or
appman config --set github_token=ghp_your_token_here
```

---

# Update Failures

## Update Fails with "No Candidate"

**Symptom:** `appman update` or `appman upgrade` shows "no candidate found".

**Causes & Fixes:**
- No matching architecture: Try `--no-filter`
- Source metadata corrupted: Run `appman repair <appname>`
- GitHub rate limited: Set `GITHUB_TOKEN`

## --force-remove Fails

**Symptom:** Update with `--force-remove` fails and app is gone.

**Recovery:**
```bash
appman install <appname>
```
Index metadata may be restored automatically.

## zsync/AppImageUpdate Fails

**Symptom:** Delta update fails.

**Fix:** Skip zsync and use full download:
```bash
appman update <appname> --no-au
```

---

# Integration Issues

## Desktop Entry Not Created

**Symptom:** App doesn't appear in application menu.

**Checks:**
1. Verify `integrate` config is not `no`:
   ```bash
   appman config --show | grep integrate
   ```
2. Check xdg tools work:
   ```bash
   xdg-desktop-menu install --novendor ~/.local/share/applications/appman-app.desktop
   ```

## Icon Not Showing

**Symptom:** Generic icon in menu/launcher.

**Checks:**
1. Icon file exists: `ls ~/.local/share/appman/v2/app/app.png`
2. Desktop entry references correct icon path

---

# Daemon Issues

## Daemon Not Updating

**Symptom:** Automatic updates not running.

**Checks:**
1. Check service status:
   ```bash
   systemctl --user status appman-daemon
   ```
2. Check timer is active:
   ```bash
   systemctl --user list-timers | grep appman
   ```
3. Check logs:
   ```bash
   journalctl --user -u appman-daemon -n 50
   ```

## Daemon Logs Show Errors

**Fix:**
1. Restart daemon:
   ```bash
   systemctl --user restart appman-daemon
   ```
2. Check GitHub token is set
3. Verify network connectivity