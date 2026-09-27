#!/usr/bin/env bash
# Build script for appman using Docker
# Compiles the application without requiring Go on the host

set -euo pipefail

readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly PROJECT_ROOT="${SCRIPT_DIR}"
readonly DOCKERFILE="${PROJECT_ROOT}/Dockerfile.build"

APP_NAME="appman"
VERSION="dev"
COMMIT="unknown"
BUILD_TIME="unknown"
TARGET_OS="linux"
TARGET_ARCH="amd64"
OUTPUT_DIR="${PROJECT_ROOT}/dist"
NO_CACHE=false

readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly NC='\033[0m'

log_info() { echo -e "${BLUE}[INFO]${NC} $*"; }
log_success() { echo -e "${GREEN}[SUCCESS]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*" >&2; }
die() { log_error "$@"; exit 1; }

usage() {
    cat << EOF
Usage: $(basename "$0") [OPTIONS]

Build appman using Docker without requiring Go on the host.

OPTIONS:
    -v, --version VERSION       Version string (default: auto-detect from git)
    -c, --commit COMMIT         Git commit hash (default: auto-detect from git)
    -t, --build-time TIME       Build timestamp (default: current UTC time)
    -o, --output-dir DIR        Output directory (default: ./dist)
    --os OS                     Target OS: linux|darwin|windows (default: linux)
    --arch ARCH                 Target architecture: amd64|arm64 (default: amd64)
    --no-cache                  Build without Docker cache
    -h, --help                  Show this help message
EOF
}

parse_args() {
    while [[ $# -gt 0 ]]; do
        case $1 in
            -v|--version) VERSION="$2"; shift 2 ;;
            -c|--commit) COMMIT="$2"; shift 2 ;;
            -t|--build-time) BUILD_TIME="$2"; shift 2 ;;
            -o|--output-dir) OUTPUT_DIR="$2"; shift 2 ;;
            --os) TARGET_OS="$2"; shift 2 ;;
            --arch) TARGET_ARCH="$2"; shift 2 ;;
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

    local platform="${TARGET_OS}/${TARGET_ARCH}"
    local tag="appman:${VERSION}-${TARGET_OS}-${TARGET_ARCH}"
    local ext=""
    [[ "$TARGET_OS" = "windows" ]] && ext=".exe"
    local binary_name="${APP_NAME}${ext}"
    local output_binary="${OUTPUT_DIR}/${APP_NAME}-${TARGET_OS}-${TARGET_ARCH}${ext}"

    log_info "Building ${APP_NAME} for ${platform}"
    log_info "Version: ${VERSION}, Commit: ${COMMIT}"

    mkdir -p "$OUTPUT_DIR"

    local build_args=(
        build --platform "$platform"
        --build-arg "VERSION=${VERSION}"
        --build-arg "COMMIT=${COMMIT}"
        --build-arg "BUILD_TIME=${BUILD_TIME}"
        --build-arg "TARGETOS=${TARGET_OS}"
        --build-arg "TARGETARCH=${TARGET_ARCH}"
        --tag "$tag"
        --file "$DOCKERFILE"
    )
    [[ "$NO_CACHE" == "true" ]] && build_args+=(--no-cache)
    build_args+=("$PROJECT_ROOT")

    docker "${build_args[@]}"

    log_info "Extracting binary..."
    local container_id
    container_id=$(docker create "$tag")
    docker cp "${container_id}:/app/${binary_name}" "$output_binary"
    docker rm "$container_id" >/dev/null

    chmod +x "$output_binary"
    ln -sf "$(basename "$output_binary")" "${OUTPUT_DIR}/${APP_NAME}"

    log_success "Binary: ${output_binary}"
    "$output_binary" --version
}

main "$@"