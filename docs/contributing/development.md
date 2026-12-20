# Development Guide

## Prerequisites

- Go 1.22+
- Git
- GCC (for CGO dependencies: `beeep`, `appimage-update`)
- XDG utilities (`xdg-desktop-menu`, `xdg-icon-resource`) for desktop integration testing
- `golangci-lint` (for linting)
- Docker (for cross-platform builds via `build.sh`)

## Quick Start

```bash
# Clone and build
git clone https://github.com/FanSoftLab/appman.git
cd appman
make build

# Run tests
make test

# Run linter
make lint

# Install locally
make install

# Run directly
./appman --help
```

## Makefile Targets

| Target | Description |
|--------|-------------|
| `help` | Show available targets |
| `build` | Build binary with version embedding |
| `test` | Run tests with race detector and coverage |
| `test-short` | Run tests without race detector |
| `lint` | Run golangci-lint |
| `install` | Install to `~/.local/bin` |
| `clean` | Remove build artifacts |
| `release` | Build multi-arch binaries (linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64) |
| `version` | Show version info |
| `deps` | Download and tidy dependencies |
| `verify` | Verify dependencies |
| `vet` | Run `go vet` |
| `fmt` | Format code with `gofmt` |
| `fmt-check` | Check formatting (CI) |
| `ci` | Run all CI checks (fmt-check, vet, test, lint) |

## Version Embedding

Version info is embedded at build time via `-ldflags`:

```bash
go build -ldflags="-s -w \
  -X main.BuildVersion=$(git describe --tags --always --dirty) \
  -X main.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  -X main.BuildSource=$(git rev-parse --short HEAD)" \
  -o appman .
```

Output:
```
appman Build:v0.3.0-5-gabc1234 2026-10-04T12:00:00Z
source: abc1234
```

## Project Structure

```
appman/
├── main.go              # CLI entry point (urfave/cli v2)
├── cli.go               # Command handlers
├── config/              # Configuration
├── appimage/            # Core AppImage operations
├── daemon/              # Background daemon
├── index/               # Release index (catalog, GitHub)
├── search/              # Fuzzy search engine
├── catalog/             # Catalog management
├── types/               # Shared types
├── internal/helpers/    # Utilities
├── logging/             # Logging
├── tui/                 # Terminal UI
├── exceptions/          # Sentinel errors
└── assets/              # Static assets
```

## Testing

```bash
# All tests with race detection and coverage
go test -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Specific package
go test -v ./appimage/...

# Run example tests (documentation)
go test -v -run Example ./config/...

# Benchmarks
go test -bench=. -benchmem ./search/engine/...
```

### Test Guidelines

- Table-driven tests for core logic
- Example tests (`ExampleXxx`) for library-like packages
- Mock external dependencies (HTTP, filesystem)
- Test both success and error paths
- Use `testify` for assertions if needed

## Linting

```bash
# Install golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run
golangci-lint run

# Or via Makefile
make lint
```

Default linters: `gofmt`, `goimports`, `govet`, `staticcheck`, `errcheck`, `gosimple`, `ineffassign`, `unused`, `misspell`, `prealloc`, `bodyclose`, `goconst`, `gocritic`, `gocyclo`, `goheader`, `godot`, `gofumpt`, `goimports`, `golint`, `gosec`, `gospell`, `ineffassign`, `lll`, `misspell`, `nakedret`, `noctx`, `nolintlint`, `prealloc`, `staticcheck`, `stylecheck`, `typecheck`, `unconvert`, `unparam`, `unused`, `whitespace`

## Code Style

- Standard Go formatting (`gofmt` / `gofumpt`)
- Run `go vet` before committing
- Follow effective Go guidelines
- Error handling: wrap with `fmt.Errorf("...: %w", err)`, use `errors.Is/As`
- Logging: use `logging.GetLogger()` (structured, leveled)
- Context propagation: pass `context.Context` through call chains

## Debugging

```bash
# Enable debug logging
APPMAN_DEBUG=1 appman install firefox

# Build with debug symbols
go build -gcflags="all=-N -l" -o appman-debug .

# Use delve
dlv debug . -- install firefox

# Profile CPU
go test -cpuprofile=cpu.prof -bench=. ./search/engine/...
go tool pprof cpu.prof

# Profile memory
go test -memprofile=mem.prof -bench=. ./search/engine/...
go tool pprof mem.prof
```

## Adding a New Command

1. Add command builder in `main.go::buildCommands()`
2. Add handler in `cli.go` (wrapper + implementation)
3. Add types in `types/` if needed
4. Update `README.md` command reference
5. Add tests

Example pattern:
```go
// main.go
func buildMyCommand() *cli.Command {
    return &cli.Command{
        Name: "mycmd",
        Usage: "Description",
        Action: myCmdCliContextWrapper,
    }
}

// cli.go
func myCmdCliContextWrapper(c *cli.Context) error {
    // Parse flags, load config, call core logic
    return core.MyCmd(options, config)
}
```

## Adding a New Package

1. Create directory under `appman/` (e.g., `appman/newpkg/`)
2. Add `newpkg.go` with package logic
3. Add `newpkg_test.go` with tests
4. Import in `main.go` or `cli.go` as needed
5. Update `docs/architecture.md` if significant

## Configuration System

Config file: `~/.config/appman/config.json`

```go
// Load
cfg, err := config.NewAppmanConfig(path)

// Access
cfg.LocalStore
cfg.MirrorRoot

// Modify & save
cfg.Integrate = "yes"
cfg.Write(path)
```

Environment variable overrides:
- `APPMAN_CONFIG_DIR` - Config directory
- `APPMAN_DATA_DIR` - Data directory
- `APPMAN_MIRROR` - Catalog mirror template
- `APPMAN_MIRROR_ROOT` - Catalog mirror root
- `DEBUG` - Enable debug logging

## Release Process

1. Update `CHANGELOG.md`
2. Tag release: `git tag v0.x.y`
3. Push tag: `git push origin v0.x.y`
4. GitHub Actions builds multi-arch binaries
5. Binaries attached to release automatically

Or manual release:
```bash
make release
# Binaries in dist/
# Upload to GitHub Releases manually
```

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

## Dependencies

Key dependencies (see `go.mod`):

| Package | Purpose |
|---------|---------|
| `urfave/cli/v2` | CLI framework |
| `survey/v2` | Interactive prompts |
| `go-github/v31` | GitHub API |
| `appimage-update` | zsync delta updates |
| `beeep` | Desktop notifications |
| `progressbar/v3` | Download progress |
| `go-log` | Structured logging |
| `xdg` | XDG directories |

Update dependencies:
```bash
go get -u ./...
go mod tidy
make test
```

## CI/CD

GitHub Actions workflow (`.github/workflows/go.yml`):
- Test on Ubuntu (amd64, arm64)
- Lint with golangci-lint
- Build multi-arch binaries
- Run on push/PR to main

## Common Tasks

### Add a new config option
1. Add field to `config.Store` in `config/config.go`
2. Add default in `config.init.go::PopulateDefaults()`
3. Add CLI flag in `main.go::buildConfigCommand()`
4. Handle in `cli.go::setConfigValue()`

### Add a new catalog source type
1. Add type to `catalog.Source.Type` in `catalog/types.go`
2. Handle in `catalog/resolve.go::ResolveApp()`
3. Update `appimage` install logic for new source

### Modify search algorithm
1. Edit `search/engine/scorer.go` (BM25)
2. Edit `search/engine/search.go` (query processing)
3. Add benchmarks in `search/engine/benchmark_test.go`
4. Run accuracy tests: `go test -v ./search/engine/... -run Accuracy`

## Troubleshooting

### Build fails with CGO errors
```bash
# Install GCC and dependencies
sudo apt install gcc libc6-dev  # Debian/Ubuntu
sudo dnf install gcc glibc-devel  # Fedora
```

### Tests fail with "no candidate" errors
- Check network connectivity
- Verify catalog mirror is accessible
- Run with `APPMAN_DEBUG=1` for details

### AppImage won't run after install
```bash
# Check FUSE
fusermount -V
# Ensure libfuse2 or libfuse3 installed

# Check executable bit
chmod +x ~/.local/share/appman/v2/app/app.AppImage
```

## Resources

- [Go Style Guide](https://google.github.io/styleguide/go/)
- [Effective Go](https://go.dev/doc/effective_go)
- [urfave/cli v2 docs](https://cli.urfave.org/v2/)
- [AppImage specification](https://docs.appimage.org/)
- [zsync/AppImageUpdate](https://github.com/AppImage/AppImageUpdate)

## UI style

When changing CLI/TUI output, follow [ui-style.md](../ui-style.md).
