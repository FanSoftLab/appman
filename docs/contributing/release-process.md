# Release Process

## Versioning
Appman follows [Semantic Versioning](https://semver.org/) (`MAJOR.MINOR.PATCH`) for tagged releases.

## Release Steps

### 1. Update CHANGELOG.md
Add release notes for the new version under `## [vX.Y.Z] - YYYY-MM-DD`.

### 2. Tag Release
```bash
git tag v0.X.Y
git push origin v0.X.Y
```

### 3. GitHub Actions Build
Pushing the tag triggers the release workflow (`.github/workflows/go.yml`):
- Tests on Ubuntu (amd64, arm64)
- Lint with golangci-lint
- Multi-arch binary build
- Binaries attached to GitHub Release automatically

### 4. Manual Release (Alternative)
```bash
make release
# Binaries in dist/
# Upload to GitHub Releases manually
```

## Build Metadata
Version embedded at build time via `-ldflags`:
- `main.BuildVersion` — Git tag or commit
- `main.BuildTime` — UTC timestamp
- `main.BuildSource` — Commit hash or "github"

```bash
go build -ldflags="-s -w \
  -X main.BuildVersion=$(git describe --tags --always --dirty) \
  -X main.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  -X main.BuildSource=$(git rev-parse --short HEAD)" \
  -o appman .
```

## Release Channels
| Channel | Description |
|---------|-------------|
| **Tagged releases** (`vX.Y.Z`) | Stable snapshots matching the changelog |
| **`continuous`** | Rolling builds from main branch (not semver; use only if you accept breakage) |

## Docker Build
```bash
# Default (linux/amd64)
./build.sh

# Specific version
./build.sh -v v0.3.0

# Cross-compile
./build.sh --os linux --arch arm64
./build.sh --os darwin --arch arm64
./build.sh --os windows --arch amd64
```

Uses `Dockerfile.build` with multi-stage build.

## Post-Release
- Verify binaries work on target platforms
- Update documentation if needed
- Announce release