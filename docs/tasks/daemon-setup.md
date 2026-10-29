# Daemon Setup

## Goal
Enable automatic background update checks for installed AppImages.

## Prerequisites
- appman installed
- systemd (user mode)
- Internet access

## Install systemd User Service
```bash
appman daemon --install
```
This installs:
- Service unit: `~/.config/systemd/user/appman-daemon.service`
- Timer unit: `~/.config/systemd/user/appman-daemon.timer`
- Runs `appman daemon` periodically (default: daily)

## Run Daemon Manually (One-Time Sync)
```bash
appman daemon
```
Checks all installed apps for updates once and exits.

## Check Daemon Status
```bash
systemctl --user status appman-daemon
```

## View Daemon Logs
```bash
# Follow logs
journalctl --user -u appman-daemon -f

# Last 50 lines
journalctl --user -u appman-daemon -n 50
```

## Restart Daemon
```bash
systemctl --user restart appman-daemon
```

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

## Configuration
Daemon uses the same config as CLI:
- `~/.config/appman/config.json`
- Catalog settings from `~/.config/appman/catalogs.json`
- GitHub token from config or `GITHUB_TOKEN` environment

## Verification
```bash
# Check timer is active
systemctl --user list-timers | grep appman

# Check last run
journalctl --user -u appman-daemon -n 10

# Manual run test
appman daemon
```

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| "Failed to setup systemd" | systemd user not available | Check `systemctl --user status`; enable user lingering |
| Daemon not updating | Timer not active | `systemctl --user enable --now appman-daemon.timer` |
| "Permission denied" | No write to data dir | Fix permissions: `chmod -R u+rwX ~/.local/share/appman ~/.config/appman` |
| GitHub rate limited | No token / low limit | Set `GITHUB_TOKEN` in config or environment |
| Updates not applied | Daemon runs but no changes | Check logs: `journalctl --user -u appman-daemon -f` |

## Timer Configuration
Default timer runs daily. To change frequency, edit the timer unit:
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

## Related
- [Update AppImages](update-appimages.md) — Manual update commands
- [Configuration](../getting-started/configuration.md) — GitHub token for daemon