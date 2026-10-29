# Catalogs

## Overview
Catalogs are lists of applications used for **search** and **install by short name** (`appman install <name>`). They do **not** affect `appman install --github` / `--from <url>` or updates of already installed apps.

## Catalog Types

| Type | Description | Location |
|------|-------------|----------|
| **Official** | Built-in remote catalog (community AppImage index) | Configured via `Mirror`/`MirrorRoot` in config |
| **Personal** | Your local catalog (GitHub apps only) | `~/.config/appman/catalogs.json` → `personal` |
| **Remote** | Additional catalogs from HTTP, GitHub, or local file | `~/.config/appman/catalogs.json` → `remotes[]` |

## Official Catalog
The official catalog is the public AppImage index behind `MirrorRoot` in config (default: `https://g.srev.in/get-appimage`).

- Thousands of applications
- Can be enabled/disabled
- Lowest priority (after personal and remotes)
- Fetched on demand during search/install

**Structure (per app):**
```json
{
  "firefox": {
    "name": "Firefox",
    "description": "Web browser",
    "categories": ["Network", "WebBrowser"],
    "core": {
      "latest": {
        "version": "120.0",
        "url": "https://.../firefox-120.0-x86_64.AppImage",
        "arch": "x86_64",
        "sha256": "...",
        "upd_info": "..."
      }
    },
    "github": "mozilla/firefox"
  }
}
```

Appman queries `{Mirror}/{appname}/core.json` for individual app metadata.

## Personal Catalog
Your local catalog of GitHub-sourced applications.

**Stored in:** `~/.config/appman/catalogs.json` under `personal`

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

**Supported origin types:**
- **HTTPS URL** — Fetched and cached locally (read-only)
- **GitHub repo** — `owner/repo` or `github.com/owner/repo` (reads `catalog.json` from repo root)
- **Local file** — `file:///path/to/catalog.json` or `/path/to/catalog.json` (editable via `catalog apps` commands)

## Catalog Priority
Resolution order for `appman install <name>` and `appman search`:

1. **Personal** (if enabled)
2. **Remotes** (by priority: 1 = highest)
3. **Official** (if enabled)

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

## Related
- [Manage Catalogs](../tasks/manage-catalogs.md) — Enable/disable, add, remove, prioritize
- [Personal Catalog](../tasks/personal-catalog.md) — Your curated app list
- [Search Catalog](../tasks/search-catalog.md) — Find apps across catalogs
- [Catalog Format](../reference/catalog-format.md) — JSON schema reference