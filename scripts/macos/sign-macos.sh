#!/bin/bash
set -euo pipefail

[[ "$(uname -s)" == Darwin ]] || { echo 'Signing requires macOS.' >&2; exit 1; }
: "${MACOS_SIGN_IDENTITY:?Set the Developer ID Application identity name}"
: "${MACOS_NOTARY_PROFILE:?Set the notarytool keychain profile name}"
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
ARCHIVE="$ROOT/dist/$(python3 -B scripts/macos/verify-macos.py --print-archive-name)"
[[ -f "$ARCHIVE" ]] || { echo 'Run python3 -B scripts/build_package.py macos first.' >&2; exit 1; }
python3 -B scripts/macos/verify-macos.py --package-only --archive "$ARCHIVE"
python3 -B scripts/ffmpeg/verify-release-sources.py

LOCK="$ROOT/.dist-signed.build-lock"
mkdir "$LOCK"
WORK=''
cleanup() {
    if [[ -n "$WORK" ]]; then rm -rf "$WORK"; fi
    rmdir "$LOCK"
}
trap cleanup EXIT
WORK="$(mktemp -d "$ROOT/.dist-signed.stage-XXXXXX")"
PACKAGE="$WORK/wx-mini-video-macos"
ditto -x -k "$ARCHIVE" "$PACKAGE"
APP="$PACKAGE/wx-mini-video.app"
for item in ffmpeg/ffmpeg-amd64 ffmpeg/ffmpeg-arm64 ffmpeg/LICENSE.txt THIRD-PARTY-NOTICES.md; do
    [[ -f "$PACKAGE/$item" && ! -L "$PACKAGE/$item" ]] || { echo "Missing or symlinked package file: $item" >&2; exit 1; }
done
[[ -z "$(find "$APP" -type l -print -quit)" ]] || { echo 'Unexpected symlink inside app.' >&2; exit 1; }
while IFS= read -r -d '' item; do
    case "${item#"$APP"/}" in
        Contents/Info.plist|Contents/MacOS/wx-mini-video|Contents/Resources/logo.icns) ;;
        *) echo "Unexpected file inside app: $item" >&2; exit 1 ;;
    esac
done < <(find "$APP" -type f -print0)

codesign --force --options runtime --timestamp --entitlements "$ROOT/scripts/macos/macos-entitlements.plist" --sign "$MACOS_SIGN_IDENTITY" "$APP"
codesign --verify --deep --strict "$APP"
ditto -c -k --keepParent "$APP" "$WORK/notary.zip"
xcrun notarytool submit "$WORK/notary.zip" --keychain-profile "$MACOS_NOTARY_PROFILE" --wait
xcrun stapler staple "$APP"
xcrun stapler validate "$APP"
spctl --assess --type execute --verbose "$APP"

mkdir "$WORK/artifacts"
SIGNED="$WORK/artifacts/wx-mini-video-macos-universal.zip"
ditto -c -k --keepParent "$PACKAGE" "$SIGNED"
for item in ffmpeg/ffmpeg-amd64 ffmpeg/ffmpeg-arm64 ffmpeg/LICENSE.txt THIRD-PARTY-NOTICES.md; do
    unzip -p "$SIGNED" "wx-mini-video-macos/$item" | cmp - "$PACKAGE/$item"
done
python3 -B - "$SIGNED" "$ROOT/dist-signed" <<'PY'
from pathlib import Path
import sys
from scripts.build_package import promote, write_checksum

archive = Path(sys.argv[1])
write_checksum(archive.parent, archive)
promote(archive.parent, Path(sys.argv[2]))
PY
echo 'Signed and notarized package created. Real WeChat acceptance is still required.'
