# Export/Import Format

Appman supports exporting and importing installed AppImages via JSON manifests.

## Export Format

Command: `appman export [file]`

**Output (stdout or file):**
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
| `appimage.index` | Installed from Appman/AppImage catalog |
| `direct.url` | Installed from direct URL or local file |

For `git.github`: `slug` contains `owner/repo`
For `appimage.index`: `slug` contains catalog app name
For `direct.url`: `from` contains original URL, `slug` may be empty

## Import Format

Command: `appman import <file> [flags]`

**Input:** JSON file produced by `appman export` (format version 1)

### Import Modes

| Flag | Behavior |
|------|----------|
| (default) | Prefer pinned versions from export file |
| `--latest`, `-l` | Always install newest available release |
| `--yes`, `-y` | Skip confirmation prompt |
| `--reinstall` | Reinstall even if already present |
| `--silent`, `-q` | Reduce interactive prompts |

### Import Logic

For each app in the manifest:

1. **Skip check** - If already installed and `--reinstall` not set → skip
2. **Version selection**:
   - Default: Use `version` from manifest (pinned)
   - `--latest`: Ignore manifest version, fetch latest
3. **Source resolution**:
   - `git.github` → `appman install --github --from <slug> <executable> [--version <version>]`
   - `appimage.index` → `appman install <executable> [--version <version>]`
   - `direct.url` → `appman install --from <from> <executable> [--version <version>]`
4. **Integration** - If `integrated: true`, force desktop integration
5. **Fallback** - If GitHub install fails, retry via catalog by name

### Example Import Session

```bash
$ appman import apps.json --latest --yes

◆  Import apps.json
   Apps:  3
   Mode:  latest available versions

◆  [1/3] bruno  (latest)
   ✓  done

◆  [2/3] firefox  (latest)
   ✓  done

◆  [3/3] custom-app  (latest)
   ✓  done

◆  Import finished
   3 installed  ·  0 skipped  ·  0 failed
```

## Use Cases

### Backup & Restore
```bash
# Backup
appman export ~/backups/appman-$(date +%F).json

# Restore on same machine
appman import ~/backups/appman-2026-10-04.json --yes

# Restore on new machine (pinned versions)
appman import ~/backups/appman-2026-10-04.json --yes
```

### Reproducible Environments
```bash
# Lock versions for CI/CD
appman export ci-apps.json
# Commit ci-apps.json to repo

# In CI
appman import ci-apps.json --yes
```

### Migration
```bash
# Export from old machine
appman export apps.json

# Import on new machine with latest versions
appman import apps.json --latest --yes
```

## Version Compatibility

| Export Version | Appman Version | Notes |
|----------------|----------------|-------|
| 1 | v0.3.0+ | Current format |

Future versions will maintain backward compatibility.

## Programmatic Access

The export format is stable JSON suitable for scripting:

```bash
# Get list of installed app names
appman export - | jq -r '.apps[].executable'

# Get GitHub-sourced apps
appman export - | jq -r '.apps[] | select(.source=="git.github") | .executable'

# Check for outdated apps (compare with latest)
appman export - | jq -r '.apps[] | "\(.executable) \(.version)"'
```

## Notes

- Export includes **all** installed apps (no filtering)
- Private/local AppImages (installed via `--from ./file.AppImage`) export with `source: "direct.url"` and `from` containing the original path/URL
- Import respects `--silent` for non-interactive installs where supported
- Failed imports don't stop the batch (unless all fail)
- Exit code: 0 on success, non-zero if any app failed