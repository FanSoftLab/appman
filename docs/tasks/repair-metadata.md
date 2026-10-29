# Repair Metadata

## Goal
Fix install metadata so automatic updates work correctly.

## Prerequisites
- AppImage installed via appman
- Knowledge of correct source (GitHub slug or catalog name)

## When to Repair
- Direct-URL installs that are actually GitHub release assets
- Missing asset name or architecture pattern
- Empty or wrong source type (catalog vs GitHub)
- Updates fail with "no candidate" or wrong source

## Repair All Apps
```bash
appman repair
```
Scans all installed apps and fixes common metadata issues.

## Repair Single App
```bash
appman repair firefox
```
Repairs only the specified app.

## Force GitHub Source
```bash
appman repair firefox --github --from usebruno/bruno
```
- `--github` — sets source to GitHub
- `--from` — GitHub `owner/repo` slug
- **App name is required** (prevents retargeting every install by mistake)

## What Gets Fixed
- Source type (catalog ↔ GitHub ↔ direct URL)
- GitHub slug (`owner/repo`)
- Asset name pattern
- Architecture pattern
- Update info (zsync/AppImageUpdate)

## Verification
```bash
# Check repaired app
appman info firefox

# Test update
appman update firefox --dry-run
```
Confirms source shows correct type and slug.

## Troubleshooting

| Symptom | Cause | Fix |
|---------|-------|-----|
| "--github requires --from owner/repo" | Missing `--from` with `--github` | Provide both flags: `--github --from owner/repo` |
| "Nothing to repair" | All metadata looks correct | No action needed |
| "Repaired X app(s)" | Metadata fixed | Run `appman update <app>` to verify |
| Update still fails after repair | Wrong slug / network issue | Verify slug with `appman info`, check network/token |

## Common Scenarios

### Installed via Direct URL, Actually GitHub
```bash
# Original install
appman install --from https://github.com/usebruno/bruno/releases/download/v1.2.0/bruno.AppImage

# Repair to enable GitHub updates
appman repair bruno --github --from usebruno/bruno
```

### Missing Asset Pattern (Multi-AppImage Repo)
```bash
# Repair with correct slug
appman repair myapp --github --from owner/repo
```

### Wrong Source Type
```bash
# App shows "Direct URL" but should be "GitHub"
appman repair myapp --github --from owner/repo
```

## Related
- [Update AppImages](update-appimages.md) — Test updates after repair
- [Install AppImages](install-appimages.md) — Original install methods