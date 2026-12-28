#!/usr/bin/env bash
# uninstall.sh — remove appman from the system
#
# Always removes the binary and optional systemd user unit.
# Config, catalogs, and installed AppImages are removed only after confirmation
# (or with explicit flags).
#
# Examples:
#   ./uninstall.sh
#   ./uninstall.sh --yes --purge-config
#   ./uninstall.sh --yes --purge-all

# cURL one-liner:
#   curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/master/uninstall.sh | bash
#   curl -fsSL https://raw.githubusercontent.com/FanSoftLab/appman/master/uninstall.sh | bash -s -- -y --purge-all
set -euo pipefail

readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly NC='\033[0m'

ASSUME_YES=false
PURGE_CONFIG=false
PURGE_DATA=false
PURGE_ALL=false
PREFIX=""

log_info() { echo -e "${BLUE}ℹ${NC}  $*"; }
log_ok() { echo -e "${GREEN}✓${NC}  $*"; }
log_warn() { echo -e "${YELLOW}!${NC}  $*"; }
log_err() { echo -e "${RED}✗${NC}  $*" >&2; }

usage() {
	cat <<'USAGE'
Usage: uninstall.sh [OPTIONS]

Remove appman binaries and optionally user data.

OPTIONS:
  --prefix DIR       Also check DIR/bin/appman (default: search PATH + common locations)
  --purge-config     Remove ~/.config/appman (after confirmation unless -y)
  --purge-data       Remove the installed apps and catalogs; other files in the store stay
  --purge-all        Equivalent to --purge-config --purge-data
  -y, --yes          Do not prompt (still only deletes what flags allow)
  -h, --help         Show this help

EXAMPLES:
  ./uninstall.sh
  ./uninstall.sh -y --purge-config
  ./uninstall.sh -y --purge-all

Without --purge-*: only the appman binary and systemd unit are removed;
installed AppImages and config remain on disk.
USAGE
}

confirm() {
	local msg="$1"
	if [[ "$ASSUME_YES" == true ]]; then
		return 0
	fi
	local ans=""
	# With "curl | bash" stdin is this script, so ask on the terminal itself.
	if ! { read -r -p "$msg [y/N] " ans </dev/tty; } 2>/dev/tty; then
		return 1
	fi
	case "$ans" in
		y|Y|yes|YES) return 0 ;;
		*) return 1 ;;
	esac
}

# Without a --purge flag, -y must not count as consent to delete data.
confirm_unselected() {
	[[ "$ASSUME_YES" != true ]] && confirm "$1"
}

# json_string FILE KEY prints a top-level string value of a compact JSON file.
json_string() {
	sed -n 's/.*"'"$2"'":"\([^"]*\)".*/\1/p' "$1" | sed 's/\\u0026/\&/g; s/\\u003c/</g; s/\\u003e/>/g'
}

# delete_integration ENTRY STORE removes the command link, the icon link and the
# menu entry of an app. Links to other places and foreign menu entries stay.
delete_integration() {
	local entry="$1" store="$2" name link menu
	name="$(json_string "$entry" executable)"
	[[ -n "$name" && "$name" != */* ]] || return 0
	for link in "$HOME/.local/bin/$name" "$(json_string "$entry" icon_path_hicolor)"; do
		if [[ -L "$link" && "$(realpath -m -- "$link")" == "$store/"* ]]; then
			rm -f -- "$link"
		fi
	done
	menu="${XDG_DATA_HOME:-$HOME/.local/share}/applications/$name.desktop"
	if [[ -f "$menu" ]] && grep -qxF "X-Appman-Id=$name" "$menu"; then
		rm -f -- "$menu"
	fi
}

# delete_store removes only files that the index names, never the whole
# directory: the store can be a folder such as ~/Downloads.
delete_store() {
	local store entry key file
	store="$(realpath -m -- "$1")"
	for entry in "$store"/index/*.json; do
		[[ -f "$entry" ]] && grep -q '"filepath":"' "$entry" || continue
		delete_integration "$entry" "$store"
		for key in filepath icon_path desktop_file; do
			file="$(json_string "$entry" "$key")"
			[[ -n "$file" ]] || continue
			# Resolve the directory only: the file itself can be a link.
			file="$(realpath -m -- "$(dirname -- "$file")")/$(basename -- "$file")"
			[[ "$file" == "$store/"* ]] && rm -f -- "$file"
		done
		rm -f -- "$entry"
	done
	rm -f -- "$store"/.appman-*.AppImage
	rm -rf -- "$store/catalogs/personal" "$store/catalogs/remote"
	# rmdir keeps directories that still hold files.
	rmdir -- "$store/index" "$store/icons" "$store/desktop" "$store/catalogs" "$store" 2>/dev/null || true
}

while [[ $# -gt 0 ]]; do
	case "$1" in
		--prefix) PREFIX="$2"; shift 2 ;;
		--purge-config) PURGE_CONFIG=true; shift ;;
		--purge-data) PURGE_DATA=true; shift ;;
		--purge-all) PURGE_ALL=true; PURGE_CONFIG=true; PURGE_DATA=true; shift ;;
		-y|--yes) ASSUME_YES=true; shift ;;
		-h|--help) usage; exit 0 ;;
		*) log_err "Unknown option: $1"; usage; exit 1 ;;
	esac
done

# --- locate binaries ---
CANDIDATES=()
if [[ -n "$PREFIX" ]]; then
	CANDIDATES+=("${PREFIX}/bin/appman")
fi
if command -v appman >/dev/null 2>&1; then
	CANDIDATES+=("$(command -v appman)")
fi
CANDIDATES+=(
	"${HOME}/.local/bin/appman"
	"/usr/local/bin/appman"
	"/usr/bin/appman"
)

# dedupe
SEEN=""
BINS=()
for b in "${CANDIDATES[@]}"; do
	[[ -z "$b" || ! -e "$b" ]] && continue
	case " $SEEN " in
		*" $b "*) continue ;;
	esac
	SEEN="$SEEN $b"
	BINS+=("$b")
done

log_info "Appman uninstall"

if [[ ${#BINS[@]} -eq 0 ]]; then
	log_warn "No appman binary found on PATH or in common locations"
else
	for b in "${BINS[@]}"; do
		if [[ -w "$b" ]] || [[ -w "$(dirname "$b")" ]]; then
			rm -f "$b" && log_ok "Removed binary: $b"
		else
			log_warn "Need privileges to remove: $b"
			sudo rm -f "$b" && log_ok "Removed binary: $b" || log_err "Failed to remove $b"
		fi
	done
fi

# --- systemd user unit ---
UNIT_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
for u in appmand.service appman-daemon.service; do
	if [[ -f "${UNIT_DIR}/${u}" ]]; then
		if confirm "Remove systemd user unit ${u}?"; then
			systemctl --user disable --now "$u" 2>/dev/null || true
			rm -f "${UNIT_DIR}/${u}"
			systemctl --user daemon-reload 2>/dev/null || true
			log_ok "Removed ${UNIT_DIR}/${u}"
		else
			log_info "Kept ${UNIT_DIR}/${u}"
		fi
	fi
done

# --- resolve config / data paths ---
CONFIG_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/appman"
CONFIG_JSON="${CONFIG_DIR}/config.json"
LOCAL_STORE="${HOME}/.local/applications"

if [[ -f "$CONFIG_JSON" ]]; then
	# best-effort parse local_store from JSON
	if command -v python3 >/dev/null 2>&1; then
		parsed="$(python3 -c "import json,sys; print(json.load(open(sys.argv[1])).get('local_store',''))" "$CONFIG_JSON" 2>/dev/null || true)"
		[[ -n "$parsed" ]] && LOCAL_STORE="$parsed"
	fi
fi
# shellcheck disable=SC2088 # config.json may hold a literal "~/"
if [[ "$LOCAL_STORE" == "~/"* ]]; then
	LOCAL_STORE="${HOME}/${LOCAL_STORE:2}"
fi

# --- config purge (always ask unless already decided with -y and flag) ---
if [[ -d "$CONFIG_DIR" ]]; then
	do_cfg=false
	if [[ "$PURGE_CONFIG" == true ]]; then
		if confirm "Delete configuration directory ${CONFIG_DIR}? (config.json, catalogs.json, …)"; then
			do_cfg=true
		fi
	else
		if confirm_unselected "Also delete configuration ${CONFIG_DIR}? [not selected — say y to purge]"; then
			do_cfg=true
		fi
	fi
	if [[ "$do_cfg" == true ]]; then
		rm -rf "$CONFIG_DIR"
		log_ok "Removed config: $CONFIG_DIR"
	else
		log_info "Kept config: $CONFIG_DIR"
	fi
else
	log_info "No config directory at $CONFIG_DIR"
fi

# --- data purge (AppImages + index) ---
if [[ -d "$LOCAL_STORE" ]]; then
	do_data=false
	if [[ "$PURGE_DATA" == true ]]; then
		if confirm "Delete all apps installed by appman in ${LOCAL_STORE}?"; then
			do_data=true
		fi
	else
		if confirm_unselected "Also delete AppImage data ${LOCAL_STORE}? [not selected — say y to purge]"; then
			do_data=true
		fi
	fi
	if [[ "$do_data" == true ]]; then
		delete_store "$LOCAL_STORE"
		if [[ -e "$LOCAL_STORE" ]]; then
			log_ok "Removed the apps from $LOCAL_STORE"
			log_info "Kept files that appman did not install: $LOCAL_STORE"
		else
			log_ok "Removed data: $LOCAL_STORE"
		fi
	else
		log_info "Kept data: $LOCAL_STORE"
	fi
else
	log_info "No data directory at $LOCAL_STORE"
fi

# leftovers hint
if command -v appman >/dev/null 2>&1; then
	log_warn "appman still found at $(command -v appman) — remove manually if needed"
else
	log_ok "appman binary no longer on PATH"
fi

log_ok "Uninstall finished"
