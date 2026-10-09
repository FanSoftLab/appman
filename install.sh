#!/usr/bin/env bash
# install.sh — install appman system-wide or for the current user
#
# Examples:
#   ./install.sh                          # install user-local binary (~/.local/bin)
#   ./install.sh --prefix /usr/local      # system-wide (needs sudo)
#   ./install.sh --from ./dist/appman-linux-amd64
#   ./install.sh --build                  # build with ./build.sh then install
#   curl -fsSL .../install.sh | bash      # if published (pass --from URL)

# cURL one-liner (user install):
#   curl -fsSL https://raw.githubusercontent.com/nikolya/appman/main/install.sh | bash
#   curl -fsSL https://raw.githubusercontent.com/nikolya/appman/main/install.sh | bash -s -- --prefix /usr/local
set -euo pipefail

readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly NC='\033[0m'

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PREFIX="${HOME}/.local"
BIN_NAME="appman"
FROM_PATH=""
DO_BUILD=false
ASSUME_YES=false

log_info() { echo -e "${BLUE}ℹ${NC}  $*"; }
log_ok() { echo -e "${GREEN}✓${NC}  $*"; }
log_warn() { echo -e "${YELLOW}!${NC}  $*"; }
log_err() { echo -e "${RED}✗${NC}  $*" >&2; }
die() { log_err "$@"; exit 1; }

usage() {
	cat <<'USAGE'
Usage: install.sh [OPTIONS]

Install the appman binary and ensure the install directory is on PATH.

OPTIONS:
  --prefix DIR     Install prefix (default: ~/.local → binary in ~/.local/bin)
  --from PATH|URL  Binary to install (default: search ./dist, then build)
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
			tmp="$(mktemp)"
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

	if [[ "$DO_BUILD" == true ]] || [[ -f "${SCRIPT_DIR}/build.sh" ]]; then
		log_info "No binary found — building with build.sh"
		( cd "$SCRIPT_DIR" && bash ./build.sh --os "$os" --arch "$arch" ) || die "build failed"
		for cand in \
			"${SCRIPT_DIR}/dist/${BIN_NAME}-${os}-${arch}" \
			"${SCRIPT_DIR}/dist/${BIN_NAME}"
		do
			[[ -f "$cand" ]] && { echo "$cand"; return; }
		done
	fi
	die "No appman binary found. Build first or pass --from PATH"
}

SRC="$(resolve_binary)"
log_info "Source binary: $SRC"

mkdir -p "$BIN_DIR"
install -m 755 "$SRC" "$TARGET"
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
