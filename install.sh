#!/usr/bin/env sh
set -eu

REPO="${WX_MINI_VIDEO_REPO:-muzijin701/wx-mini-video}"
INSTALL_DIR="${WX_MINI_VIDEO_INSTALL_DIR:-$HOME/.local/share/wx-mini-video}"
BIN_DIR="${WX_MINI_VIDEO_BIN_DIR:-$HOME/.local/bin}"
LOCAL_ARCHIVE="${WX_MINI_VIDEO_ARCHIVE:-}"
NO_MODIFY_PATH="${WX_MINI_VIDEO_NO_MODIFY_PATH:-0}"

OS_RAW="$(uname -s)"
if [ "$OS_RAW" != "Darwin" ]; then
  echo "Error: wx-mini-video only publishes releases for Windows and macOS (detected '$OS_RAW')." >&2
  exit 1
fi

TMP_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

if [ -n "$LOCAL_ARCHIVE" ]; then
  ARCHIVE_PATH="$LOCAL_ARCHIVE"
else
  API_URL="https://api.github.com/repos/$REPO/releases/latest"
  RELEASE_JSON="$TMP_DIR/release.json"
  echo "Fetching latest release metadata from $REPO..."
  curl -fsSL "$API_URL" -o "$RELEASE_JSON"

  ASSET_URL="$(grep -Eo 'https://[^"[:space:]]+/wx-mini-video-[0-9]+\.[0-9]+\.[0-9]+([-.][0-9A-Za-z.]+)?-macos-universal-unsigned\.zip"' "$RELEASE_JSON" | head -n 1 || true)"
  if [ -z "$ASSET_URL" ]; then
    ASSET_URL="$(grep -Eo 'https://[^"[:space:]]+/wx-mini-video-macos-universal-unsigned\.zip"' "$RELEASE_JSON" | head -n 1 || true)"
  fi
  if [ -z "$ASSET_URL" ]; then
    echo "Error: Could not find macOS release asset in $REPO." >&2
    exit 1
  fi
  SUMS_URL="$(grep -Eo 'https://[^"]+/SHA256SUMS\.txt' "$RELEASE_JSON" | head -n 1 || true)"
  if [ -z "$SUMS_URL" ]; then
    echo "Error: No SHA256SUMS.txt asset found in latest release of $REPO." >&2
    exit 1
  fi

  ASSET_URL="${ASSET_URL%\"}"
  ARCHIVE_PATH="$TMP_DIR/${ASSET_URL##*/}"
  echo "Downloading $ASSET_URL..."
  curl -fsSL "$ASSET_URL" -o "$ARCHIVE_PATH"

  SUMS_PATH="$TMP_DIR/SHA256SUMS.txt"
  curl -fsSL "$SUMS_URL" -o "$SUMS_PATH"
  ASSET_NAME="${ASSET_URL##*/}"
  EXPECTED_HASH="$(awk -v target="$ASSET_NAME" '$2 == target || $2 == "*" target { print $1; exit }' "$SUMS_PATH" | tr '[:upper:]' '[:lower:]')"
  if [ -z "$EXPECTED_HASH" ]; then
    echo "Error: Checksum entry for '$ASSET_NAME' not found in SHA256SUMS.txt." >&2
    exit 1
  fi
  if command -v shasum >/dev/null 2>&1; then
    ACTUAL_HASH="$(shasum -a 256 "$ARCHIVE_PATH" | awk '{print $1}' | tr '[:upper:]' '[:lower:]')"
  elif command -v sha256sum >/dev/null 2>&1; then
    ACTUAL_HASH="$(sha256sum "$ARCHIVE_PATH" | awk '{print $1}' | tr '[:upper:]' '[:lower:]')"
  else
    echo "Error: Neither shasum nor sha256sum is available to verify archive checksum." >&2
    exit 1
  fi
  if [ "$ACTUAL_HASH" != "$EXPECTED_HASH" ]; then
    echo "Error: SHA256 verification failed for $ASSET_NAME (expected $EXPECTED_HASH, got $ACTUAL_HASH)." >&2
    exit 1
  fi
  echo "Verified SHA256 checksum."
fi

EXTRACT_DIR="$TMP_DIR/extract"
mkdir -p "$EXTRACT_DIR"
unzip -q "$ARCHIVE_PATH" -d "$EXTRACT_DIR"
SRC_DIR="$EXTRACT_DIR"
if [ ! -d "$SRC_DIR/wx-mini-video.app" ] && [ -d "$EXTRACT_DIR/wx-mini-video-macos" ]; then
  SRC_DIR="$EXTRACT_DIR/wx-mini-video-macos"
fi

if [ ! -f "$SRC_DIR/wx-mini-video.app/Contents/MacOS/wx-mini-video" ]; then
  echo "Error: Archive verification failed: wx-mini-video executable not found." >&2
  exit 1
fi

# Installed binaries use ~/.wx-mini-video instead of portable data/ next to the executable.
rm -rf "$SRC_DIR/data"

INSTALL_NAME="$(basename -- "$INSTALL_DIR")"
PARENT_DIR="$(dirname -- "$INSTALL_DIR")"
mkdir -p -- "$PARENT_DIR" "$BIN_DIR"
INSTALL_DIR="${PARENT_DIR%/}/$INSTALL_NAME"

for link in "$BIN_DIR/wx-mini-video" "$BIN_DIR/wxmv"; do
  if [ -d "$link" ] && [ ! -L "$link" ]; then
    echo "Error: Cannot replace directory '$link' with a symlink." >&2
    exit 1
  fi
done

BACKUP_DIR=""
if [ -e "$INSTALL_DIR" ] || [ -L "$INSTALL_DIR" ]; then
  if [ ! -d "$INSTALL_DIR" ] || [ -L "$INSTALL_DIR" ]; then
    echo "Error: Install path '$INSTALL_DIR' must be a directory that is not a link." >&2
    exit 1
  fi
  for entry in "$INSTALL_DIR"/* "$INSTALL_DIR"/.*; do
    [ -e "$entry" ] || [ -L "$entry" ] || continue
    base="$(basename "$entry")"
    case "$base" in
      .|..|wx-mini-video.app|ffmpeg|README.md|THIRD-PARTY-NOTICES.md|.wx-mini-video-install) ;;
      *)
        echo "Error: Refusing to overwrite non-empty directory '$INSTALL_DIR' containing unrelated entry '$base'. Use a dedicated subdirectory." >&2
        exit 1
        ;;
    esac
  done
  BACKUP_DIR="${INSTALL_DIR}.bak.$$"
  if [ -e "$BACKUP_DIR" ] || [ -L "$BACKUP_DIR" ] || ! mv "$INSTALL_DIR" "$BACKUP_DIR"; then
    echo "Error: Failed to move existing installation '$INSTALL_DIR' to '$BACKUP_DIR' (stop running wx-mini-video processes and retry)." >&2
    exit 1
  fi
fi

restore_backup() {
  rm -rf "$INSTALL_DIR" || return 1
  if [ -e "$INSTALL_DIR" ] || [ -L "$INSTALL_DIR" ]; then
    return 1
  fi
  if [ -n "$BACKUP_DIR" ] && [ -d "$BACKUP_DIR" ]; then
    mv "$BACKUP_DIR" "$INSTALL_DIR" || return 1
  fi
  return 0
}

if ! mkdir "$INSTALL_DIR" ||
   ! cp -RP "$SRC_DIR"/. "$INSTALL_DIR"/ ||
   ! printf '%s\n' "wx-mini-video" > "$INSTALL_DIR/.wx-mini-video-install" ||
   ! chmod +x "$INSTALL_DIR/wx-mini-video.app/Contents/MacOS/wx-mini-video" ||
   ! ln -snf "$INSTALL_DIR/wx-mini-video.app/Contents/MacOS/wx-mini-video" "$BIN_DIR/wx-mini-video" ||
   ! ln -snf "$INSTALL_DIR/wx-mini-video.app/Contents/MacOS/wx-mini-video" "$BIN_DIR/wxmv"; then
  echo "Error: Failed to install into '$INSTALL_DIR'." >&2
  if ! restore_backup; then
    echo "Error: Could not restore '$INSTALL_DIR'. Backup directory: '$BACKUP_DIR'." >&2
  fi
  exit 1
fi
if [ -d "$INSTALL_DIR/ffmpeg" ]; then
  chmod +x "$INSTALL_DIR"/ffmpeg/ffmpeg-* 2>/dev/null || true
fi
if [ -n "$BACKUP_DIR" ] && [ -d "$BACKUP_DIR" ]; then
  rm -rf "$BACKUP_DIR"
fi

if [ "$NO_MODIFY_PATH" != "1" ]; then
  case ":${PATH}:" in
    *":${BIN_DIR}:"*) ;;
    *)
      echo "Note: Add '$BIN_DIR' to your PATH (e.g., export PATH=\"$BIN_DIR:\$PATH\")."
      ;;
  esac
fi

echo "Installed wx-mini-video (macOS unsigned preview) successfully!"
echo "Program directory: $INSTALL_DIR"
echo "Data directory:    $HOME/.wx-mini-video"
echo "Run: $BIN_DIR/wx-mini-video (or short alias: $BIN_DIR/wxmv, or open \"$INSTALL_DIR/wx-mini-video.app\")"
