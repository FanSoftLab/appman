# Update Failures

## No Candidate Found

**Symptom:** `appman update` or `appman upgrade` reports "no candidate found for your architecture".

**Causes:**
- AppImage not available for current architecture
- Catalog metadata outdated
- GitHub release has no matching asset

**Fixes:**
1. Try with all architectures:
   ```bash
   appman update <appname> --no-filter
   ```
2. Repair metadata:
   ```bash
   appman repair <appname>
   ```
3. Check GitHub releases manually for available assets

## GitHub Rate Limit Exceeded

**Symptom:** "rate limit exceeded" or 403 errors.

**Fix:**
```bash
export GITHUB_TOKEN=ghp_your_token_here
# or
appman config --set github_token=ghp_your_token_here
```

## Embedded Update Information Fails

**Symptom:** The error starts with "update information:".

**Cause:** The address in the AppImage does not work, does not use HTTPS, or the `.zsync` file is damaged.

**Fix:** Set a source for the app, then update it:
```bash
appman repair <appname> --github --from owner/repo
appman update <appname> --no-au
```

## Version Comparison Issues

**Symptom:** App shows as up to date but newer version exists.

**Cause:** Non-semver version tags (e.g., dates, build numbers).

**Fix:** Force reinstall:
```bash
appman update <appname> --force
```

## Network Timeout

**Symptom:** Update hangs or times out on large repositories.

**Fix:** Uses fast `GetLatestRelease` path with network timeout. If still slow, try:
```bash
appman update <appname> --select-first --silent
```