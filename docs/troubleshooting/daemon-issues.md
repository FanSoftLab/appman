# Daemon Issues

## Daemon Not Running

**Symptom:** Automatic updates not happening.

**Checks:**
1. Service status:
   ```bash
   systemctl --user status appman-daemon
   ```
2. Timer status:
   ```bash
   systemctl --user list-timers | grep appman
   ```
3. Enable if disabled:
   ```bash
   systemctl --user enable --now appman-daemon.timer
   ```

## Daemon Logs Show Errors

**Check logs:**
```bash
journalctl --user -u appman-daemon -n 50
journalctl --user -u appman-daemon -f  # follow
```

## GitHub Rate Limited in Daemon

**Symptom:** Daemon logs show 403/rate limit errors.

**Fix:** Set GitHub token in config (persists across daemon runs):
```bash
appman config --set github_token=ghp_your_token_here
```
Or set environment variable for user session:
```bash
# Add to ~/.bashrc or ~/.profile
export GITHUB_TOKEN=ghp_your_token_here
```

## Permission Denied in Daemon

**Symptom:** Daemon can't write to data directory.

**Fix:**
```bash
chmod -R u+rwX ~/.local/share/appman
chmod -R u+rwX ~/.config/appman
```

## Daemon Installed But Timer Not Active

**Symptom:** `appman daemon --install` ran but no automatic updates.

**Fix:**
```bash
systemctl --user daemon-reload
systemctl --user enable --now appman-daemon.timer
```

## Change Timer Frequency

**Default:** Daily. To change:

```bash
systemctl --user edit appman-daemon.timer
```

Add:
```ini
[Timer]
OnCalendar=daily
Persistent=true
```

Options: `hourly`, `daily`, `weekly`, `*-*-* 03:00:00` (specific time).

## Manual Sync Test

**Test daemon logic manually:**
```bash
appman daemon
```
Runs one sync cycle in foreground.

## Disable Daemon

```bash
systemctl --user disable --now appman-daemon.timer
```

## Uninstall Daemon

```bash
systemctl --user disable --now appman-daemon.timer
rm ~/.config/systemd/user/appman-daemon.service
rm ~/.config/systemd/user/appman-daemon.timer
systemctl --user daemon-reload
```