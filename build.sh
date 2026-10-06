#!/usr/bin/env bash
# Build script for appman using Docker with BuildKit
# Supports cross-compilation for multiple platforms

set -euo pipefail

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly PROJECT_ROOT="${SCRIPT_DIR}"

APP_NAME="appman"
VERSION="dev"
COMMIT="unknown"
BUILD_TIME="unknown"
PLATFORMS="linux/amd64"
BUILD_TARGET="all"
RUN_TESTS=false
NO_CACHE=false
OUTPUT_DIR="${PROJECT_ROOT}/dist"

readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly NC='\033[0m'

log_info() { echo -e "${BLUE}[INFO]${NC} $*"; }
log_success() { echo -e "${GREEN}[SUCCESS]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*" >&2; }
die() { log_error "$@"; exit 1; }

usage() {
    cat << EOF
Usage: $(basename "$0") [OPTIONS]

Build appman using Docker with BuildKit. Supports cross-compilation.

OPTIONS:
    -v, --version VERSION       Version string (default: auto-detect from git tags)
    -c, --commit COMMIT         Git commit hash (default: auto-detect from git)
    -t, --build-time TIME       Build timestamp (default: current UTC time)
    -p, --platforms PLATFORMS   Comma-separated list of platforms (default: linux/amd64)
                                Examples: linux/amd64,linux/arm64,darwin/amd64,windows/amd64
    -o, --output-dir DIR        Output directory (default: ./dist)
    --run-tests                 Run tests during build
    --no-cache                  Build without Docker cache
    -h, --help                  Show this help message

CACHE LAYERING:
    - System deps (apt) cached unless Dockerfile changes
    - Go modules cached unless go.mod/go.sum change
    - Rebuilds only recompile unless dependencies change

EXAMPLES:
    $(basename "$0")                              # Build for linux/amd64
    $(basename "$0") -p linux/amd64,linux/arm64   # Multi-arch Linux
    $(basename "$0") -p linux/amd64,darwin/amd64,windows/amd64  # All desktop
    $(basename "$0") --run-tests                  # Run tests in build
    $(basename "$0") --no-cache                   # Force full rebuild
EOF
}

parse_args() {
    while [[ $# -gt 0 ]]; do
        case $1 in
            -v|--version) VERSION="$2"; shift 2 ;;
            -c|--commit) COMMIT="$2"; shift 2 ;;
            -t|--build-time) BUILD_TIME="$2"; shift 2 ;;
            -p|--platforms) PLATFORMS="$2"; shift 2 ;;
            -o|--output-dir) OUTPUT_DIR="$2"; shift 2 ;;
            --run-tests) RUN_TESTS=true; shift ;;
            --no-cache) NO_CACHE=true; shift ;;
            -h|--help) usage; exit 0 ;;
            *) die "Unknown option: $1" ;;
        esac
    done
}

detect_version() {
    if [[ "$VERSION" == "dev" ]] && git -C "$PROJECT_ROOT" rev-parse --git-dir >/dev/null 2>&1; then
        VERSION=$(git -C "$PROJECT_ROOT" describe --tags --always --dirty 2>/dev/null || echo "dev")
    fi
    if [[ "$COMMIT" == "unknown" ]] && git -C "$PROJECT_ROOT" rev-parse --git-dir >/dev/null 2>&1; then
        COMMIT=$(git -C "$PROJECT_ROOT" rev-parse --short HEAD 2>/dev/null || echo "unknown")
    fi
    if [[ "$BUILD_TIME" == "unknown" ]]; then
        BUILD_TIME=$(date -u +'%Y-%m-%dT%H:%M:%SZ')
    fi
}

main() {
    parse_args "$@"
    detect_version

    export DOCKER_BUILDKIT=1

    log_info "Building ${APP_NAME}"
    log_info "Version: ${VERSION}"
    log_info "Commit:  ${COMMIT}"
    log_info "Time:    ${BUILD_TIME}"
    log_info "Platforms: ${PLATFORMS}"
    log_info "Run tests: ${RUN_TESTS}"

    mkdir -p "$OUTPUT_DIR"

    local build_args=(
        build
        --build-arg "APP_VERSION=${VERSION}"
        --build-arg "BUILD_TIME=${BUILD_TIME}"
        --build-arg "BUILD_COMMIT=${COMMIT}"
        --build-arg "PLATFORMS=${PLATFORMS}"
        --build-arg "RUN_TESTS=${RUN_TESTS}"
        --build-arg "BUILD_TARGET=${BUILD_TARGET}"
        --target exporter
        --output "type=local,dest=${OUTPUT_DIR}"
    )

    [[ "$NO_CACHE" == "true" ]] && build_args+=(--no-cache)

    build_args+=("$PROJECT_ROOT")

    log_info "Starting Docker build..."
    docker "${build_args[@]}"

    log_info "Build artifacts in ${OUTPUT_DIR}/build/bin/:"
    find "${OUTPUT_DIR}/build/bin" -type f -name "appman*" | while read -r binary; do
        chmod +x "$binary"
        log_success "  $binary"
        "$binary" --version 2>/dev/null || true
    done

    log_success "Done! Binaries in ${OUTPUT_DIR}/build/bin/"
    log_info "Cache legend: system deps | go modules | compile"
    log_info "  - Edit code only:     compile layer rebuilds"
    log_info "  - Change go.mod:        go modules + compile rebuild"
    log_info "  - Change Dockerfile:    system deps + go modules + compile"
}

main "$@"