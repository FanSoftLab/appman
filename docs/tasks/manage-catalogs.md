# Manage Catalogs

## Goal
Enable, disable, add, remove, and prioritize application catalogs.

## Prerequisites
- appman installed
- Internet access (for remote catalogs)

## Catalog Types

| Type | Description | Location |
|------|-------------|----------|
| **Official** | Built-in community AppImage index | Configured via `Mirror`/`MirrorRoot` in config |
| **Personal** | Your local catalog (GitHub apps only) | `~/.config/appman/catalogs.json` → `personal` |
| **Remote** | Extra catalogs from HTTP, GitHub, or local file | `~/.config/appman/catalogs.json` → `remotes[]` |

## Priority Order
For `appman install <name>` and `appman search`:
1. Personal (if enabled)
2. Remotes (by priority: 1 = highest)
3. Official (if enabled)

## List Catalogs
```bash
appman catalog list
```
Shows source, priority, ID, app count, status, and origin.

## Enable / Disable

### Enable
```bash
appman catalog enable official
appman catalog enable personal
appman catalog enable <remote-id>
```

### Disable
```bash
appman catalog disable official
appman catalog disable personal
appman catalog disable <remote-id>
```

If all catalogs disabled, search and install-by-name explain how to re-enable.

## Remote Catalogs

### Add Remote
```bash
# From HTTPS URL (JSON catalog)
appman catalog add https://example.com/catalog.json --name my-catalog

# From GitHub repository (reads catalog.json from repo root)
appman catalog add github.com/owner/repo --name my-catalog
appman catalog add owner/repo --name my-catalog

# From local file (editable)
appman catalog add /path/to/catalog.json --name my-catalog
appman catalog add file:///path/to/catalog.json --name my-catalog
```
- `--name` sets local ID (optional; derived from origin if omitted)
- HTTPS/GitHub remotes are read-only in appman
- Local file remotes are editable via `catalog apps` commands

### Remove Remote
```bash
appman catalog remove <remote-id>
```

### Update Remote Cache
```bash
appman catalog update              # all remotes
appman catalog update <remote-id>  # specific remote
```

### Edit Remote
```bash
appman catalog edit <remote-id> --name new-name --origin https://new-url.com/catalog.json
```
- `--name` — change display name
- `--origin` — change origin URL (re-fetches catalog)

### Change Remote Priority
```bash
# Move up (higher priority = earlier in list)
appman catalog move <remote-id> up

# Move down (lower priority)
appman catalog move <remote-id> down

# Set absolute position (1 = highest among remotes)
appman catalog priority <remote-id> 1
```

## Import Catalog
```bash
# Import as remote catalog
appman catalog import https://example.com/catalog.json

# Import into personal catalog (merges GitHub apps)
appman catalog import https://example.com/catalog.json --as-personal
appman catalog import ./catalog.json --as-personal --force
```
- `--as-personal` — merges into personal catalog
- `--force` — overwrites existing personal entries
- `--name` — sets remote ID when importing as remote

## Verification
```bash
appman catalog list
```
Confirms catalogs appear with correct status, priority, and origin.

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| "Specify: official \| personal \| <remote-id>" | No target provided | Provide catalog type or remote ID |
| "Remote catalog id required" | No ID for remove/edit | Run `appman catalog list` to see IDs |
| "URL or path required" | No origin for add | Provide URL, GitHub repo, or path |
| "Failed to fetch" | Network / invalid URL | Check URL, network, try `catalog update` |
| "Catalog already exists" | Duplicate remote ID | Use different `--name` or remove existing |
| Personal catalog not editable | Only GitHub apps allowed | Personal catalog only accepts GitHub-sourced apps |

## Related
- [Personal Catalog](personal-catalog.md) — Manage your curated app list
- [Search Catalog](search-catalog.md) — Find apps across catalogs
- [Catalog Format](../reference/catalog-format.md) — JSON schema reference