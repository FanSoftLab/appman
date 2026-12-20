# Versioning

## Appman Version
Appman follows [Semantic Versioning](https://semver.org/) (`MAJOR.MINOR.PATCH`) for tagged releases.

### Version Sources
| Source | How Determined |
|--------|----------------|
| **Git tags** | Preferred. `git describe --tags` (e.g., `v0.3.1`) |
| **Build script** | `./build.sh -v <version>` embeds via `-ldflags` into `BuildVersion` |
| **Dev builds** | If no tag: short commit hash, or `(local dev build)` |
| **Build metadata** | `BuildTime` (UTC) and optional `BuildSource` (e.g., `github`) embedded at compile time |

### Check Running Version
```bash
appman version
# or
appman --version
```

**Output format:**
```
appman Build:v0.3.1 2026-09-27T12:00:00Z
source: abc1234
```

### Release Channels
| Channel | Description |
|---------|-------------|
| **Tagged releases** (`vX.Y.Z`) | Stable snapshots matching the changelog |
| **`continuous`** | Rolling builds from main branch (not semver; use only if you accept breakage) |

> **Note:** AppImage *packages* managed by appman use whatever version tags the upstream project publishes (catalog / GitHub Releases). That is independent of appman's own version.

## AppImage Versions
Each installed AppImage has its own version, determined by its source:

| Source | Version Determined By |
|--------|----------------------|
| **Catalog** | `core.json` `latest.version` field |
| **GitHub** | GitHub release tag name |
| **Direct URL** | Extracted from filename or `--version` flag |

### Version Comparison
- Semantic versioning when possible (e.g., `1.2.0` > `1.1.9`)
- Falls back to release date comparison for non-semver versions
- `--force` flag bypasses version check (reinstalls same version)

### Pinned Versions (Export/Import)
- Export records installed version in manifest
- Import defaults to pinned versions from manifest
- `--latest` flag ignores manifest, fetches newest available

## Version Embedding (Build)
```bash
go build -ldflags="-s -w \
  -X main.BuildVersion=$(git describe --tags --always --dirty) \
  -X main.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  -X main.BuildSource=$(git rev-parse --short HEAD)" \
  -o appman .
```

**Output:**
```
appman Build:v0.3.0-5-gabc1234 2026-10-04T12:00:00Z
source: abc1234
```

## Version in CLI Help
```bash
appman --help
# Shows version in header
```

## Related
- [CHANGELOG](../../CHANGELOG.md) — Version history and release notes
- [Release Process](../contributing/release-process.md) — How to cut a release
- [Export/Import](../tasks/export-import.md) — Version pinning in manifests