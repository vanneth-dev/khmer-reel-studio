#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_NAME="Khmer Reel Studio.app"
SRC_APP="${ROOT_DIR}/${APP_NAME}"
DEST_APP="/Applications/${APP_NAME}"

if [[ ! -d "${SRC_APP}" ]]; then
  echo "App bundle not found at ${SRC_APP}. Build it first."
  exit 1
fi

osascript -e 'tell application "Khmer Reel Studio" to quit' >/dev/null 2>&1 || true
pkill -f "Khmer Reel Studio" >/dev/null 2>&1 || true
sleep 1

rm -rf "${DEST_APP}"
cp -R "${SRC_APP}" "${DEST_APP}"
xattr -cr "${DEST_APP}" >/dev/null 2>&1 || true
touch "${DEST_APP}" "${DEST_APP}/Contents/Info.plist" "${DEST_APP}/Contents/Resources/iconfile.icns"

LSREGISTER="/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"
if [[ -x "${LSREGISTER}" ]]; then
  "${LSREGISTER}" -f "${DEST_APP}" >/dev/null 2>&1 || true
fi

killall Finder >/dev/null 2>&1 || true
killall Dock >/dev/null 2>&1 || true
sleep 1

open "${DEST_APP}"
echo "Reinstalled ${DEST_APP} and refreshed macOS icon cache."
