# Release Process

## Versioning
Appman follows [Semantic Versioning](https://semver.org/) (`MAJOR.MINOR.PATCH`) for tagged releases.

## Release Steps

### 1. Update CHANGELOG.md
Add release notes for the new version under `## [vX.Y.Z] - YYYY-MM-DD`.

### 2. Check the release
```bash
go test -race ./...
goreleaser release --snapshot --clean   # builds everything, publishes nothing
```

Files are in `.goreleaser/dist/`. The run stops when `THIRD_PARTY_LICENSES.txt` is out of date: run `make licenses`.

### 3. Tag and publish
Commit everything first, then set `GITHUB_TOKEN`:
```bash
git tag -a vX.Y.Z -m vX.Y.Z
git push origin master vX.Y.Z
goreleaser release --clean
```

GoReleaser uploads `appman-linux-amd64`, `appman-linux-arm64`, `LICENSE`, `THIRD_PARTY_LICENSES.txt` and `checksums.txt`.

### 4. Build without GoReleaser
`make release` writes the same binaries to `dist/`. It also clears the Go build cache.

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
./build.sh --arch arm64
```

Uses `Dockerfile.build` with multi-stage build.

## Post-Release
- Verify binaries work on target platforms
- Update documentation if needed
- Announce release