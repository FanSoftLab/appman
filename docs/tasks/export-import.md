# Export and Import

## Goal
Backup installed AppImages to a portable JSON manifest and restore them.

## Prerequisites
- At least one AppImage installed (for export)
- Export manifest file (for import)
- Internet access (for import)

## Export

### Export All Installed Apps
```bash
# To file
appman export apps.json
appman export -o ~/appman-apps.json

# To stdout
appman export > my-apps.json
appman export - | jq .
```

### Output Format
```json
{
  "format": "appman-export",
  "version": 1,
  "exported_at": "2026-10-04T12:00:00Z",
  "apps": [
    {
      "executable": "bruno",
      "version": "v1.2.0",
      "source": "git.github",
      "slug": "usebruno/bruno",
      "from": "",
      "integrated": true
    },
    {
      "executable": "firefox",
      "version": "120.0",
      "source": "appimage.index",
      "slug": "firefox",
      "from": "",
      "integrated": true
    },
    {
      "executable": "custom-app",
      "version": "1.0.0",
      "source": "direct.url",
      "slug": "",
      "from": "https://example.com/custom-app.AppImage",
      "integrated": false
    }
  ]
}
```

### Fields
| Field | Type | Description |
|-------|------|-------------|
| `format` | string | Always `"appman-export"` |
| `version` | integer | Export format version (currently 1) |
| `exported_at` | string | ISO 8601 timestamp (RFC3339) |
| `apps[]` | array | List of installed apps |

### App Entry Fields
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `executable` | string | Yes | Binary name in `~/.local/bin` (unique identifier) |
| `version` | string | No | Installed version (empty if unknown) |
| `source` | string | Yes | Source type: `git.github`, `appimage.index`, `direct.url` |
| `slug` | string | Conditional | Catalog name or GitHub `owner/repo` |
| `from` | string | Conditional | Original URL for direct URL installs |
| `integrated` | boolean | No | Whether desktop integration was performed |

### Source Values
| Value | Meaning |
|-------|---------|
| `git.github` | Installed from GitHub Releases |
| `appimage.index` | Installed from AppImage catalog |
| `direct.url` | Installed from direct URL or local file |

- For `git.github`: `slug` contains `owner/repo`
- For `appimage.index`: `slug` contains catalog app name
- For `direct.url`: `from` contains original URL, `slug` may be empty

## Import

### Import (Pinned Versions — Default)
```bash
appman import apps.json
```
Prefers versions recorded in the export file.

### Import (Latest Versions)
```bash
appman import apps.json --latest
appman import apps.json -l
```
Always installs newest available release, ignoring manifest versions.

### Non-Interactive Import
```bash
appman import apps.json --yes
appman import apps.json --latest --yes
appman import apps.json --reinstall --yes
```
- `--yes`, `-y` — skip confirmation prompt
- `--reinstall` — reinstall even if already present
- `--silent`, `-q` — reduce interactive prompts during install

### Import Logic
For each app in manifest:
1. **Skip check** — If already installed and `--reinstall` not set → skip
2. **Version selection** — Default: use manifest version; `--latest`: fetch newest
3. **Source resolution**:
   - `git.github` → `appman install --github --from <slug> <executable> [--version <version>]`
   - `appimage.index` → `appman install <executable> [--version <version>]`
   - `direct.url` → `appman install --from <from> <executable> [--version <version>]`
4. **Integration** — If `integrated: true`, force desktop integration
5. **Fallback** — If GitHub install fails, retry via catalog by name

## Use Cases

### Backup and Restore
```bash
# Backup with timestamp
appman export ~/backups/appman-$(date +%F).json

# Restore on same machine (pinned versions)
appman import ~/backups/appman-2026-10-04.json --yes

# Restore on new machine (pinned versions)
appman import ~/backups/appman-2026-10-04.json --yes
```

### Reproducible Environments (CI/CD)
```bash
# Lock versions for CI
appman export ci-apps.json
# Commit ci-apps.json to repo

# In CI pipeline
appman import ci-apps.json --yes
```

### Migration (New Machine, Latest Versions)
```bash
# Export from old machine
appman export apps.json

# Import on new machine with latest versions
appman import apps.json --latest --yes
```

## Verification
```bash
# Check export
appman export - | jq '.apps | length'

# After import
appman list
```
Confirms expected apps installed with correct versions.

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| "File path is required" | No argument to import | Run `appman import <file>` |
| "No apps in export file" | Empty manifest | Check export file has apps array |
| "Already installed — skip" | App exists, no `--reinstall` | Use `--reinstall` to force |
| "GitHub failed, trying catalog..." | GitHub install failed | Fallback to catalog; check token/network |
| "X app(s) failed to install" | One or more installs failed | Check errors above; re-run with `--latest` |
| Exit code non-zero | Any app failed | Import continues but returns error code |

## Programmatic Access
```bash
# Get installed app names
appman export - | jq -r '.apps[].executable'

# Get GitHub-sourced apps
appman export - | jq -r '.apps[] | select(.source=="git.github") | .executable'

# Check versions
appman export - | jq -r '.apps[] | "\(.executable) \(.version)"'
```

## Version Compatibility
| Export Version | Appman Version | Notes |
|----------------|----------------|-------|
| 1 | v0.3.0+ | Current format |

Future versions maintain backward compatibility.

## Related
- [Install AppImages](install-appimages.md) — Underlying install logic
- [Configuration](../getting-started/configuration.md) — GitHub token for imports