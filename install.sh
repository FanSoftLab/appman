#!/usr/bin/env bash
# Appman installer script
# Downloads and installs the latest Appman binary for your architecture
#
# Usage:
#   System-wide (requires sudo):
#     curl https://raw.githubusercontent.com/nikolya/appman/main/install.sh | sudo bash -s
#
#   Local (requires ~/.local/bin in PATH):
#     curl https://raw.githubusercontent.com/nikolya/appman/main/install.sh | bash -s
#
# Options:
#   --version VERSION    Install specific version (default: latest)
#   --prefix DIR         Install directory (default: /usr/local/bin for root, ~/.local/bin for user)
#   --help               Show this help

set -euo pipefail

readonly REPO="nikolya/appman"
readonly BINARY_NAME="appman"
readonly GITHUB_API="https://api.github.com/repos/${REPO}"
readonly RELEASES_URL="https://github.com/${REPO}/releases"

# Colors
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
Appman Installer

USAGE:
    curl https://raw.githubusercontent.com/nikolya/appman/main/install.sh | [sudo] bash -s [OPTIONS]

OPTIONS:
    --version VERSION    Install specific version tag (default: latest continuous build)
    --prefix DIR         Installation directory (default: /usr/local/bin for root, ~/.local/bin for user)
    --help               Show this help

EXAMPLES:
    # System-wide install (needs sudo)
    curl ... | sudo bash -s

    # Local user install
    curl ... | bash -s

    # Install specific version
    curl ... | bash -s -- --version v0.3.0

    # Custom prefix
    curl ... | bash -s -- --prefix /opt/bin

REQUIREMENTS:
    - curl
    - grep
    - jq (for version detection)
    - wget (optional, fallback downloader)

EOF
}

# Parse arguments
VERSION="continuous"
PREFIX=""

while [[ $# -gt 0 ]]; do
    case $1 in
        --version)
            VERSION="$2"
            shift 2
            ;;
        --prefix)
            PREFIX="$2"
            shift 2
            ;;
        --help|-h)
            usage
            exit 0
            ;;
        *)
            die "Unknown option: $1\nRun with --help for usage."
            ;;
    esac
done

# Detect architecture
detect_arch() {
    local arch
    arch=$(uname -m)
    case $arch in
        x86_64|amd64) echo "amd64" ;;
        i386|i686)    echo "386" ;;
        aarch64|arm64) echo "arm64" ;;
        armv7l|armv6l) echo "arm" ;;
        *)
            die "Unsupported architecture: $arch"
            ;;
    esac
}

# Detect OS
detect_os() {
    local os
    os=$(uname -s | tr '[:upper:]' '[:lower:]')
    case $os in
        linux)   echo "linux" ;;
        darwin)  echo "darwin" ;;
        mingw*|msys*|cygwin*) echo "windows" ;;
        *)       die "Unsupported OS: $os" ;;
    esac
}

# Check required commands
check_deps() {
    local missing=()
    for cmd in curl grep; do
        if ! command -v "$cmd" >/dev/null 2>&1; then
            missing+=("$cmd")
        fi
    done

    if [[ ${#missing[@]} -gt 0 ]]; then
        die "Missing required commands: ${missing[*]}\nPlease install them and try again."
    fi

    # jq is needed for version detection from GitHub API
    if [[ "$VERSION" == "continuous" || "$VERSION" == "latest" ]] && ! command -v jq >/dev/null 2>&1; then
        log_warn "jq not found - will try to use 'continuous' build directly"
    fi
}

# Get download URL for the binary
get_download_url() {
    local os arch version_tag
    os=$(detect_os)
    arch=$(detect_arch)

    if [[ "$os" == "windows" ]]; then
        die "Windows not supported via this installer. Download binary from $RELEASES_URL"
    fi

    if [[ "$VERSION" == "continuous" || "$VERSION" == "latest" ]]; then
        # Use the continuous build
        echo "${RELEASES_URL}/download/continuous/${BINARY_NAME}-${arch}"
        return
    fi

    # Specific version - try to get from GitHub API
    if command -v jq >/dev/null 2>&1; then
        version_tag="$VERSION"
        # Ensure version has 'v' prefix for GitHub tags
        [[ "$version_tag" =~ ^v ]] || version_tag="v${version_tag}"

        local api_url="${GITHUB_API}/releases/tags/${version_tag}"
        local asset_name="${BINARY_NAME}-${arch}"
        [[ "$os" == "windows" ]] && asset_name="${asset_name}.exe"

        log_info "Fetching release info for ${version_tag}..."
        local download_url
        download_url=$(curl -sL "$api_url" | jq -r --arg name "$asset_name" '.assets[] | select(.name == $name) | .browser_download_url')

        if [[ -n "$download_url" && "$download_url" != "null" ]]; then
            echo "$download_url"
            return
        fi

        log_warn "Asset ${asset_name} not found in release ${version_tag}"
    fi

    # Fallback: construct URL directly
    echo "${RELEASES_URL}/download/${VERSION}/${BINARY_NAME}-${arch}"
}

# Download file with progress
download_file() {
    local url="$1"
    local output="$2"

    log_info "Downloading from $url"

    if command -v wget >/dev/null 2>&1; then
        wget -q --show-progress -O "$output" "$url" || return 1
    else
        curl -fL --progress-bar -o "$output" "$url" || return 1
    fi
}

# Verify binary works
verify_binary() {
    local binary="$1"
    if "$binary" --version >/dev/null 2>&1; then
        return 0
    fi
    return 1
}

# Determine install prefix
get_prefix() {
    if [[ -n "$PREFIX" ]]; then
        echo "$PREFIX"
        return
    fi

    if [[ $EUID -eq 0 ]]; then
        echo "/usr/local/bin"
    else
        echo "$HOME/.local/bin"
    fi
}

# Main installation
main() {
    log_info "Appman Installer"
    log_info "Repository: $REPO"
    log_info "Version: $VERSION"

    check_deps

    local os arch prefix binary_name download_url tmp_dir binary_path
    os=$(detect_os)
    arch=$(detect_arch)
    prefix=$(get_prefix)
    binary_name="${BINARY_NAME}"
    [[ "$os" == "windows" ]] && binary_name="${binary_name}.exe"

    log_info "Detected: ${os}/${arch}"
    log_info "Install prefix: ${prefix}"

    # Create prefix directory
    mkdir -p "$prefix"

    # Get download URL
    download_url=$(get_download_url)
    log_info "Download URL: $download_url"

    # Download to temp file
    tmp_dir=$(mktemp -d)
    trap 'rm -rf "$tmp_dir"' EXIT

    local downloaded_binary="${tmp_dir}/${binary_name}"

    if ! download_file "$download_url" "$downloaded_binary"; then
        die "Failed to download binary from $download_url"
    fi

    chmod +x "$downloaded_binary"

    # Verify binary
    log_info "Verifying binary..."
    if ! verify_binary "$downloaded_binary"; then
        die "Downloaded binary verification failed. It may be corrupted or incompatible."
    fi

    # Show version
    local version_output
    version_output=$("$downloaded_binary" --version 2>&1 || true)
    log_info "Binary version: $version_output"

    # Install
    binary_path="${prefix}/${binary_name}"
    log_info "Installing to $binary_path"

    if [[ -f "$binary_path" ]]; then
        log_warn "Overwriting existing binary at $binary_path"
    fi

    if [[ $EUID -eq 0 && "$prefix" == "/usr/local/bin" ]] || [[ -w "$prefix" ]]; then
        cp "$downloaded_binary" "$binary_path"
    else
        # Need sudo for system directories
        sudo cp "$downloaded_binary" "$binary_path"
    fi

    log_success "Appman installed successfully!"
    log_info "Run 'appman --help' to get started."

    # Check if prefix is in PATH
    if [[ ":$PATH:" != *":$prefix:"* ]]; then
        log_warn "Install directory $prefix is not in your PATH."
        log_warn "Add it to your shell config (e.g., ~/.bashrc, ~/.zshrc):"
        log_warn "  export PATH=\"\$PATH:$prefix\""
    fi
}

main "$@"