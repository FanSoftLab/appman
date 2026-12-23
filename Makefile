# Makefile for Appman
# Provides common development tasks

.PHONY: help build test lint install clean release licenses version

# Default target
help:
	@echo "Appman Development Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  help        Show this help message"
	@echo "  build       Build the binary with version embedding"
	@echo "  test        Run tests with coverage"
	@echo "  lint        Run golangci-lint"
	@echo "  install     Install locally to ~/.local/bin"
	@echo "  clean       Remove build artifacts"
	@echo "  release     Build Linux binaries for amd64 and arm64"
	@echo "  licenses    Update THIRD_PARTY_LICENSES.txt"
	@echo "  version     Show version information"

# Version detection
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u +'%Y-%m-%dT%H:%M:%SZ')
BUILD_SOURCE := local

# Build flags
LDFLAGS := -ldflags="-s -w -X main.BuildVersion=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.BuildSource=$(COMMIT)"
BINARY_NAME := appman
BUILD_DIR := .

# Build the binary
build:
	@echo "Building $(BINARY_NAME) version $(VERSION)..."
	@go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# Run tests with coverage
test:
	@echo "Running tests..."
	@go test -race -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | tail -1

# Run tests without race detector (faster)
test-short:
	@go test ./...

# Run linter
lint:
	@echo "Running golangci-lint..."
	@golangci-lint run

# Install locally to ~/.local/bin
install: build
	@echo "Installing to ~/.local/bin/$(BINARY_NAME)..."
	@mkdir -p ~/.local/bin
	@cp $(BUILD_DIR)/$(BINARY_NAME) ~/.local/bin/$(BINARY_NAME)
	@chmod +x ~/.local/bin/$(BINARY_NAME)
	@echo "Installed. Make sure ~/.local/bin is in your PATH."

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f $(BUILD_DIR)/$(BINARY_NAME)
	@rm -f coverage.out
	@rm -rf dist/
	@go clean -cache
	@echo "Clean complete."

# Build Linux binaries for release
release: clean
	@echo "Building release binaries for version $(VERSION)..."
	@./scripts/licenses.sh --check
	@mkdir -p dist
	@cp LICENSE THIRD_PARTY_LICENSES.txt dist/
	@for arch in amd64 arm64; do \
		echo "Building linux/$$arch..."; \
		GOOS=linux GOARCH=$$arch CGO_ENABLED=0 go build $(LDFLAGS) -o dist/$(BINARY_NAME)-linux-$$arch . || exit 1; \
	done
	@echo "Release binaries in dist/:"
	@ls -la dist/

# Update the license texts of all dependencies
licenses:
	@./scripts/licenses.sh

# Show version information
version:
	@echo "Version: $(VERSION)"
	@echo "Commit:  $(COMMIT)"
	@echo "Time:    $(BUILD_TIME)"

# Download dependencies
deps:
	@go mod download
	@go mod tidy

# Verify dependencies
verify:
	@go mod verify

# Run go vet
vet:
	@go vet ./...

# Format code
fmt:
	@gofmt -s -w .

# Check formatting
fmt-check:
	@test -z "$$(gofmt -l . | grep -v vendor)" || (echo "Files need formatting:" && gofmt -l . | grep -v vendor && exit 1)

# Generate docs (placeholder for future)
docs:
	@echo "Documentation generation not yet implemented"

# CI target - runs all checks
ci: fmt-check vet test lint
	@echo "All CI checks passed!"