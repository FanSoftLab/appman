#!/usr/bin/env bash
# install.sh — install appman system-wide or for the current user
#
# Examples:
#   ./install.sh                          # install user-local binary (~/.local/bin)
#   ./install.sh --prefix /usr/local      # system-wide (needs sudo)
#   ./install.sh --from ./dist/appman-linux-amd64
#   ./install.sh --build                  # build with ./build.sh then install
#   curl -fsSL .../install.sh | bash      # downloads the latest release

# cURL one-liner (user install):
#   curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/master/install.sh | bash
#   curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/master/install.sh | sudo bash -s -- --prefix /usr/local
set -euo pipefail

readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly NC='\033[0m'

# Empty when the script is piped from curl: then there is no local checkout to use.
SCRIPT_DIR=""
if [[ -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
	SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fi
PREFIX="${HOME}/.local"
BIN_NAME="appman"
RELEASES_URL="https://github.com/FanSoftLab/appman/releases/latest/download"
FROM_PATH=""
DO_BUILD=false
ASSUME_YES=false

# Messages go to stderr: resolve_binary runs inside $(...) and its stdout is the binary path.
log_info() { echo -e "${BLUE}ℹ${NC}  $*" >&2; }
log_ok() { echo -e "${GREEN}✓${NC}  $*" >&2; }
log_warn() { echo -e "${YELLOW}!${NC}  $*" >&2; }
log_err() { echo -e "${RED}✗${NC}  $*" >&2; }
die() { log_err "$@"; exit 1; }

usage() {
	cat <<'USAGE'
Usage: install.sh [OPTIONS]

Install the appman binary and ensure the install directory is on PATH.

OPTIONS:
  --prefix DIR     Install prefix (default: ~/.local → binary in ~/.local/bin)
  --from PATH|URL  Binary to install (default: ./dist or a build in a git
                   clone, otherwise the latest release from GitHub)
  --build          Run ./build.sh before install
  -y, --yes        Non-interactive (skip PATH hints confirmation)
  -h, --help       Show this help

EXAMPLES:
  ./install.sh
  ./install.sh --prefix /usr/local          # requires write access (sudo)
  ./install.sh --from ./dist/appman-linux-amd64
  ./install.sh --build --prefix ~/.local

After install:
  appman --version
  appman config
USAGE
}

while [[ $# -gt 0 ]]; do
	case "$1" in
		--prefix) PREFIX="$2"; shift 2 ;;
		--from) FROM_PATH="$2"; shift 2 ;;
		--build) DO_BUILD=true; shift ;;
		-y|--yes) ASSUME_YES=true; shift ;;
		-h|--help) usage; exit 0 ;;
		*) die "Unknown option: $1 (see --help)" ;;
	esac
done

BIN_DIR="${PREFIX}/bin"
TARGET="${BIN_DIR}/${BIN_NAME}"

resolve_binary() {
	if [[ -n "$FROM_PATH" ]]; then
		if [[ "$FROM_PATH" =~ ^https?:// ]]; then
			local tmp
			tmp="$(mktemp -t appman-download.XXXXXX)"
			log_info "Downloading ${FROM_PATH}"
			curl -fsSL "$FROM_PATH" -o "$tmp" || die "download failed"
			chmod +x "$tmp"
			echo "$tmp"
			return
		fi
		[[ -f "$FROM_PATH" ]] || die "file not found: $FROM_PATH"
		echo "$FROM_PATH"
		return
	fi

	local arch os cand
	os="$(uname -s | tr '[:upper:]' '[:lower:]')"
	arch="$(uname -m)"
	case "$arch" in
		x86_64|amd64) arch="amd64" ;;
		aarch64|arm64) arch="arm64" ;;
	esac

	if [[ -z "$SCRIPT_DIR" ]]; then
		[[ "$DO_BUILD" == true ]] && die "--build needs a git clone: run ./install.sh --build inside it"
		download_release "$os" "$arch"
		return
	fi

	for cand in \
		"${SCRIPT_DIR}/dist/${BIN_NAME}-${os}-${arch}" \
		"${SCRIPT_DIR}/dist/${BIN_NAME}" \
		"${SCRIPT_DIR}/${BIN_NAME}" \
		"${SCRIPT_DIR}/dist/${BIN_NAME}-linux-amd64"
	do
		if [[ -f "$cand" ]]; then
			echo "$cand"
			return
		fi
	done

	# In a git clone: build from source. Piped from curl there is no build.sh.
	if [[ "$DO_BUILD" == true ]] || [[ -f "${SCRIPT_DIR}/build.sh" ]]; then
		log_info "No binary found — building with build.sh"
		( cd "$SCRIPT_DIR" && bash ./build.sh --arch "$arch" ) >&2 || die "build failed"
		for cand in \
			"${SCRIPT_DIR}/dist/${BIN_NAME}-${os}-${arch}" \
			"${SCRIPT_DIR}/dist/${BIN_NAME}"
		do
			[[ -f "$cand" ]] && { echo "$cand"; return; }
		done
	fi
	download_release "$os" "$arch"
}

# download_release fetches the latest release binary for this OS and CPU.
download_release() {
	local os="$1" arch="$2" url tmp
	url="${RELEASES_URL}/${BIN_NAME}-${os}-${arch}"
	command -v curl >/dev/null 2>&1 || die "curl is required to download ${url}"
	tmp="$(mktemp -t appman-download.XXXXXX)"
	log_info "Downloading ${url}"
	if ! curl -fsSL "$url" -o "$tmp"; then
		rm -f "$tmp"
		die "No release binary for ${os}-${arch}. Build from source: https://github.com/FanSoftLab/appman#install"
	fi
	verify_release "$tmp" "${BIN_NAME}-${os}-${arch}"
	chmod +x "$tmp"
	echo "$tmp"
}

# verify_release compares a downloaded file with checksums.txt of the release.
verify_release() {
	local file="$1" name="$2" want got
	command -v sha256sum >/dev/null 2>&1 || { rm -f "$file"; die "sha256sum is required to check ${name}"; }
	want="$(curl -fsSL "${RELEASES_URL}/checksums.txt" | awk -v n="$name" '$2 == n { print $1 }')" || want=""
	got="$(sha256sum "$file" | cut -d ' ' -f 1)"
	if [[ -z "$want" ]]; then
		rm -f "$file"
		die "No checksum for ${name} in ${RELEASES_URL}/checksums.txt"
	fi
	if [[ "$got" != "$want" ]]; then
		rm -f "$file"
		die "Checksum mismatch for ${name}: got ${got}, want ${want}"
	fi
	log_ok "Checksum is correct"
}

[[ "$(uname -s)" == Linux ]] || die "appman runs only on Linux"

SRC="$(resolve_binary)"
log_info "Source binary: $SRC"

mkdir -p "$BIN_DIR"
install -m 755 "$SRC" "$TARGET"
case "$SRC" in */appman-download.*) rm -f "$SRC" ;; esac
log_ok "Installed ${TARGET}"

# PATH check
if ! echo ":$PATH:" | grep -q ":${BIN_DIR}:"; then
	log_warn "${BIN_DIR} is not on PATH"
	SHELL_NAME="$(basename "${SHELL:-bash}")"
	RC=""
	case "$SHELL_NAME" in
		bash) RC="${HOME}/.bashrc" ;;
		zsh) RC="${HOME}/.zshrc" ;;
		fish) RC="${HOME}/.config/fish/config.fish" ;;
		*) RC="${HOME}/.profile" ;;
	esac
	log_info "Add to PATH, for example:"
	if [[ "$SHELL_NAME" == "fish" ]]; then
		echo "  fish_add_path ${BIN_DIR}"
	else
		echo "  echo 'export PATH=\"${BIN_DIR}:\$PATH\"' >> ${RC}"
		echo "  source ${RC}"
	fi
fi

if command -v appman >/dev/null 2>&1; then
	log_ok "appman is available: $(command -v appman)"
	appman --version 2>/dev/null || true
else
	log_warn "appman not yet on PATH in this shell — open a new terminal or source your shell RC"
fi

log_ok "Done. Try: appman config && appman search"
