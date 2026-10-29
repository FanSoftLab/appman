# Personal Catalog

## Goal
Manage your local catalog of GitHub-sourced applications.

## Prerequisites
- appman installed
- GitHub token recommended (for `refresh` to avoid rate limits)

## Key Points
- Only GitHub-sourced apps allowed
- App does not need to be installed first (use `--slug`)
- Stored in `~/.config/appman/catalogs.json` under `personal`
- Highest priority for search and install-by-name

## Show Personal Catalog
```bash
# Compact table
appman catalog personal show

# Verbose (card style with descriptions)
appman catalog personal show --verbose
appman catalog personal list -v
```

## Add Application

### By GitHub Slug (Not Installed)
```bash
appman catalog personal add --slug usebruno/bruno
appman catalog personal add --slug usebruno/bruno -e myname
```
- `--slug` — GitHub `owner/repo` (required)
- `-e`, `--executable` — local name (default: repo name)

### From Already-Installed GitHub App
```bash
appman catalog personal add firefox
```
- App must be installed from GitHub source
- Uses stored GitHub slug from install metadata

## Remove Application
```bash
appman catalog personal remove <appname>
```

## Edit Application
```bash
# Edit summary and categories
appman catalog personal edit firefox --summary "Web browser" --categories "Network,WebBrowser"

# Edit GitHub slug
appman catalog personal edit firefox --slug mozilla/firefox

# Edit homepage
appman catalog personal edit firefox --homepage https://mozilla.org/firefox

# Rename executable
appman catalog personal edit firefox -e firefox-beta
```

### Editable Fields
| Flag | Description |
|------|-------------|
| `--slug` | GitHub `owner/repo` |
| `-e`, `--executable` | Rename executable/ID |
| `--name` | Display name |
| `--summary`, `--description`, `--desc` | Short description |
| `--categories`, `-c` | Comma-separated categories (e.g., `Office,Utility`) |
| `--homepage` | Project homepage URL |
| `--maintainer` | Maintainer name/contact |
| `--notes` | Free-form notes |
| `--version` | Pinned/preferred version tag |
| `--url` | Direct download URL (sets source to URL) |

## Clear Entire Catalog
```bash
appman catalog personal clear          # prompts for confirmation
appman catalog personal clear --yes    # skip confirmation
```

## Export Personal Catalog
```bash
appman catalog personal export           # stdout
appman catalog personal export my-cat.json  # to file
```

## Refresh from GitHub
```bash
appman catalog personal refresh
```
Fetches latest summary, categories, version from GitHub for all personal apps.

**Requires GitHub token** (unauthenticated limit ~60 req/hour):
```bash
export GITHUB_TOKEN=ghp_your_token_here
# or set in config: appman config --set github_token=ghp_...
```

Output shows:
- `✓` updated with new version
- `·` unchanged
- `✗` failed with error

## After GitHub Install Prompt
After a normal (non-silent) GitHub install, appman may ask:
```
? Add <appname> to your personal app catalog? [y/N]
```
Answer `y` to add automatically.

## Verification
```bash
appman catalog personal show
```
Confirms apps appear with correct slug, executable, version, and metadata.

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| "--slug must be owner/repo" | Invalid slug format | Use `owner/repo` (exactly one slash) |
| "Not installed from GitHub" | App installed from catalog/URL | Personal catalog only accepts GitHub apps; use `--slug` |
| "No valid GitHub slug" | Metadata missing/corrupted | Run `appman repair <name> --github -f owner/repo` |
| "GitHub rate limit" | No token / limit exceeded | Set `GITHUB_TOKEN` environment variable |
| "Empty — add with..." | No apps in catalog | Add apps using `add` commands above |

## Related
- [Manage Catalogs](manage-catalogs.md) — Enable/disable, remote catalogs
- [Search Catalog](search-catalog.md) — Personal catalog has highest priority
- [Repair Metadata](repair-metadata.md) — Fix broken GitHub source metadata