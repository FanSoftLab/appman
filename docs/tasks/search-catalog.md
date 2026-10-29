# Search Catalog

## Goal
Find applications in the AppImage catalog.

## Prerequisites
- At least one catalog enabled (`appman catalog list` to check)
- Internet access (for remote catalogs)

## Modes

### Interactive Search (TUI)
```bash
appman search
```
- Opens fuzzy finder with preview panel
- Left: list (name, installed status, category)
- Right: preview (description, version, source)

**Keys:**
| Key | Action |
|-----|--------|
| `↑` / `↓` | Move selection |
| `Enter` | Install selected app |
| `Esc` | Quit (returns to search) |
| `Tab` | Toggle preview |
| `/` | Filter query |

**After install or cancel:** Returns to search list. If cancelled, shows brief notice.

### Non-Interactive Search
```bash
appman search firefox
```
Outputs matching apps as a table.

### Category Filter
```bash
appman search -c Office
appman search -c "Network,Utility"
appman search -c Office notes
```
- `--category`, `-c` accepts comma-separated categories (OR logic)
- Case-insensitive
- Combine with query: `appman search -c Network vlc`

### List All Categories
```bash
appman search --list-categories
```
Outputs all available categories and exits.

## Catalog Priority
Search checks catalogs in order:
1. Personal (if enabled)
2. Remotes (by priority: 1 = highest)
3. Official (if enabled)

Use `appman catalog list` to see status and priority.

## Output Format

### Interactive (TUI)
- Name with `✓` if installed
- Category tags
- Preview panel with description, version, source

### Non-Interactive (Table)
```
NAME           VERSION      SOURCE          CATEGORIES
────────────────────────────────────────────────────────
firefox        120.0        official        Network,WebBrowser
element        1.11.49      official        Network,Chat
```

### Verbose (`-v` flag)
```
firefox  v120.0  official
Web browser
Network · WebBrowser
```

## Verification
- Run `appman search <query>` and confirm expected apps appear
- Check `appman catalog list` shows enabled catalogs

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| "All catalogs are disabled" | No catalog enabled | `appman catalog enable official` or `personal` |
| "No apps found" | Query too specific / no matches | Broaden query, check spelling, try `--list-categories` |
| "Catalog fetch failed" | Network / mirror issue | Check connection, verify mirror URL in config |
| Empty results with category | Category name mismatch | Use exact category from `--list-categories` |
| TUI doesn't open | Not a TTY / redirected output | Use non-interactive mode with query argument |

## Common Flags

| Flag | Alias | Description |
|------|-------|-------------|
| `--name`, `-n` | | Search query (same as positional argument) |
| `--category`, `-c` | | Filter by category (comma-separated, OR) |
| `--list-categories` | | List all categories and exit |

## Related
- [Install AppImages](install-appimages.md) — Install from search results
- [Manage Catalogs](manage-catalogs.md) — Enable/disable/add catalogs
- [Personal Catalog](personal-catalog.md) — Your curated app list