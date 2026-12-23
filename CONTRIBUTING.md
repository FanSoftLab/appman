# Contributing to Appman

Thank you for your interest in contributing to Appman! This guide will help you get started.

## Documentation

- [README.md](./README.md) — user guide
- [LICENSES.md](./LICENSES.md) — third-party licenses
- [CHANGELOG.md](./CHANGELOG.md) — release notes

## Prerequisites

- Go 1.27 or later
- Git
- GCC (for CGO dependencies like beeep)
- `update-desktop-database` (package `desktop-file-utils`) for desktop integration testing

## Quick Start

```bash
# Clone the repository
git clone https://github.com/FanSoftLab/appman.git
cd appman

# Build from source
go build -o appman .

# Run tests
go test ./...

# Install locally
go install .
```

## Development Setup

### Using the Makefile (Recommended)

```bash
# Show available targets
make help

# Build the binary
make build

# Run tests with coverage
make test

# Run linters
make lint

# Install locally to ~/.local/bin
make install
```

### Manual Setup

```bash
# Download dependencies
go mod download

# Build
go build -ldflags "-X main.BuildVersion=$(git describe --tags) -X main.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ) -X main.BuildSource=github" -o appman .

# Run
./appman --help
```

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with race detection
go test -race ./...

# Run tests with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Code Style

- Follow standard Go formatting (`gofmt`)
- Run `go vet` before committing
- Use `golangci-lint` for additional checks:
  ```bash
  golangci-lint run
  ```

## Pull Request Process

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/your-feature-name`
3. Make your changes
4. Run tests and linters: `make test lint`
5. Commit with a clear message following conventional commits:
   ```
   feat: add support for new AppImage source
   fix: handle missing update information gracefully
   docs: update README with new installation method
   ```
6. Push to your fork and open a Pull Request

## Project Structure

```
.
├── main.go              # CLI entry point, command definitions
├── cli.go               # CLI command handlers
├── config/              # Configuration management
├── appimage/            # AppImage operations (install, update, remove)
├── daemon/              # Background update daemon (appmand)
├── index/               # Release index fetching (Appman catalog, GitHub)
├── search/              # Interactive fuzzy search
├── types/               # Shared data structures
├── internal/helpers/    # Internal utilities
├── logging/             # Centralized logging
├── tui/                 # Terminal UI utilities
├── exceptions/          # Sentinel errors
└── assets/              # Static assets (logo, screenshots)
```

## Key Packages

| Package | Purpose |
|---------|---------|
| `appimage` | Core AppImage operations |
| `config` | Configuration loading and interactive setup |
| `daemon` | Background update service |
| `index` | Release metadata from Appman catalog and GitHub |
| `search` | Fuzzy search UI |
| `types` | Shared types and options |

## Testing Guidelines

- Write table-driven tests for new functions
- Add `ExampleXxx` functions for library-like packages (config, index, types)
- Test both success and error paths
- Mock external dependencies (HTTP, file system) where possible

## Reporting Issues

- Use the GitHub issue tracker
- Include appman version (`appman --version`), OS, and steps to reproduce
- For crashes, include the full error output with `APPMAN_DEBUG=1`

## Code of Conduct

Be respectful and inclusive. This project follows the [Contributor Covenant](https://www.contributor-covenant.org/version/2/1/code_of_conduct/).