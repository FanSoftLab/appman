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

## --force-remove Fails

**Symptom:** Update with `--force-remove` fails, app is removed but reinstall fails.

**Recovery:**
```bash
appman install <appname>
```
Index metadata is restored automatically when possible.

## zsync/AppImageUpdate Fails

**Symptom:** Delta update fails with zsync error.

**Fix:** Use full download instead:
```bash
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