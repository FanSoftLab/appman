# Catalog Format Specification

Appman uses JSON-based catalogs for application discovery via `appman search` and `appman install <name>`.

## Catalog Types

| Type | Description | Location |
|------|-------------|----------|
| **Official** | Built-in remote catalog (community AppImage index) | Configured via `Mirror`/`MirrorRoot` in config |
| **Personal** | Local user catalog (GitHub apps only) | `~/.config/appman/catalogs.json` → `personal` |
| **Remote** | Additional catalogs from HTTP/GitHub/local file | `~/.config/appman/catalogs.json` → `remotes[]` |

## Official Catalog

The official catalog is fetched from `MirrorRoot` (default: `https://g.srev.in/get-appimage`).

**Structure:**
```json
{
  "apps": {
    "firefox": {
      "name": "Firefox",
      "description": "Web browser",
      "categories": ["Network", "WebBrowser"],
      "core": {
        "latest": {
          "version": "120.0",
          "url": "https://.../firefox-120.0-x86_64.AppImage",
          "arch": "x86_64",
          "upd_info": "..."
        }
      },
      "github": "mozilla/firefox"
    }
  }
}
```

Appman queries: `{Mirror}/{appname}/core.json` for individual app metadata.

## Personal Catalog

Stored in `~/.config/appman/catalogs.json` under `personal`.

**Schema:**
```json
{
  "personal": {
    "apps": {
      "bruno": {
        "id": "bruno",
        "name": "Bruno",
        "executable": "bruno",
        "version": "1.2.0",
        "integrated": true,
        "source": {
          "type": "github",
          "slug": "usebruno/bruno"
        }
      }
    }
  }
}
```

**Fields:**
| Field | Required | Description |
|-------|----------|-------------|
| `id` | Yes | Unique identifier (used as key) |
| `name` | Yes | Display name |
| `executable` | Yes | Binary name in `~/.local/bin` |
| `version` | No | Pinned version (optional) |
| `integrated` | No | Whether desktop integration was done |
| `source.type` | Yes | Must be `"github"` |
| `source.slug` | Yes | GitHub `owner/repo` |

Only GitHub-sourced apps allowed in personal catalog.

## Remote Catalogs

Added via `appman catalog add <url|github-repo|path> [--name ID]`.

**Remote catalog entry in `catalogs.json`:**
```json
{
  "remotes": [
    {
      "id": "my-catalog",
      "name": "My Catalog",
      "origin": "https://example.com/catalog.json",
      "enabled": true,
      "priority": 1,
      "local_path": "/home/user/.config/appman/catalogs/my-catalog.json"
    }
  ]
}
```

**Remote catalog JSON format (same as official but simplified):**
```json
{
  "apps": {
    "myapp": {
      "name": "My App",
      "description": "Description",
      "categories": ["Utility"],
      "source": {
        "type": "github",
        "slug": "owner/repo"
      }
    }
  }
}
```

For a direct download, use `"type": "url"`. The optional `sha256` protects the file: appman refuses a download with another checksum.

```json
"source": {
  "type": "url",
  "url": "https://example.com/MyApp-x86_64.AppImage",
  "sha256": "<64 hex digits>"
}
```

Supported origin types:
- **HTTPS URL** - Fetched and cached locally (read-only)
- **GitHub repo** - `owner/repo` or `github.com/owner/repo` (reads `catalog.json` from repo root)
- **Local file** - `file:///path/to/catalog.json` or `/path/to/catalog.json` (editable via `catalog apps` commands)

## Catalog Priority

Resolution order for `appman install <name>` and `appman search`:

1. **Personal** (if enabled)
2. **Remotes** (by priority: 1 = highest)
3. **Official** (if enabled)

## Commands

```bash
# List catalogs with status
appman catalog list

# Enable/disable
appman catalog enable official|personal|<remote-id>
appman catalog disable official|personal|<remote-id>

# Remote management
appman catalog add <url|github-repo|path> [--name ID]
appman catalog remove <remote-id>
appman catalog update [remote-id]
appman catalog edit <remote-id> [--name NAME] [--origin URL]
appman catalog move <remote-id> up|down
appman catalog priority <remote-id> <n>

# Personal catalog apps
appman catalog personal show
appman catalog personal add --slug owner/repo [-e name]
appman catalog personal add <installed-github-app>
appman catalog personal remove <appname>
appman catalog personal edit <appname> [--slug owner/repo] [-e name]
appman catalog personal clear [--yes]
appman catalog personal export [file]

# Apps in any local catalog
appman catalog apps list [personal|<remote-id>]
appman catalog apps add [personal|<remote-id>] --slug owner/repo [-e name]
appman catalog apps remove <appname> [personal|<remote-id>]
appman catalog apps edit <appname> [personal|<remote-id>] [--slug owner/repo] [-e name]

# Import
appman catalog import <url|path> [--as-personal] [--force] [--name ID]
```

## Install Without Catalogs

Catalogs are only for search and short-name install. Direct installs work without any catalog:

```bash
# GitHub release
appman install --github --from owner/repo <appname>

# Direct URL
appman install --from https://example.com/app.AppImage

# Local file
appman install --from ./app.AppImage
```

## File Locations

| File | Path |
|------|------|
| Main config | `~/.config/appman/config.json` |
| Catalog settings | `~/.config/appman/catalogs.json` |
| Personal catalog data | `~/.config/appman/catalogs.json` → `personal` |
| Remote catalog caches | `~/.config/appman/catalogs/<remote-id>.json` |