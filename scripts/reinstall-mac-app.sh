#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_NAME="Khmer Reel Studio.app"
SRC_APP="${ROOT_DIR}/${APP_NAME}"
DEST_APP="/Applications/${APP_NAME}"
SRC_PNG="${ROOT_DIR}/desktop/build/appicon.png"

if [[ ! -d "${SRC_APP}" ]]; then
  echo "App bundle not found at ${SRC_APP}. Build it first."
  exit 1
fi

osascript -e 'tell application "Khmer Reel Studio" to quit' >/dev/null 2>&1 || true
pkill -f "Khmer Reel Studio" >/dev/null 2>&1 || true
pkill -f "khmer-reel-studio" >/dev/null 2>&1 || true
if command -v lsof >/dev/null 2>&1; then
  lsof -ti :8787 | xargs kill -9 >/dev/null 2>&1 || true
fi
sleep 1

if [[ -f "${SRC_PNG}" ]] && command -v iconutil >/dev/null 2>&1; then
  TMP_ICONSET="$(mktemp -d)/AppIcon.iconset"
  mkdir -p "${TMP_ICONSET}"
  sips -s format png -s dpiHeight 72 -s dpiWidth 72 -z 16 16     "${SRC_PNG}" --out "${TMP_ICONSET}/icon_16x16.png" >/dev/null
  sips -s format png -s dpiHeight 144 -s dpiWidth 144 -z 32 32   "${SRC_PNG}" --out "${TMP_ICONSET}/icon_16x16@2x.png" >/dev/null
  sips -s format png -s dpiHeight 72 -s dpiWidth 72 -z 32 32     "${SRC_PNG}" --out "${TMP_ICONSET}/icon_32x32.png" >/dev/null
  sips -s format png -s dpiHeight 144 -s dpiWidth 144 -z 64 64   "${SRC_PNG}" --out "${TMP_ICONSET}/icon_32x32@2x.png" >/dev/null
  sips -s format png -s dpiHeight 72 -s dpiWidth 72 -z 128 128   "${SRC_PNG}" --out "${TMP_ICONSET}/icon_128x128.png" >/dev/null
  sips -s format png -s dpiHeight 144 -s dpiWidth 144 -z 256 256 "${SRC_PNG}" --out "${TMP_ICONSET}/icon_128x128@2x.png" >/dev/null
  sips -s format png -s dpiHeight 72 -s dpiWidth 72 -z 256 256   "${SRC_PNG}" --out "${TMP_ICONSET}/icon_256x256.png" >/dev/null
  sips -s format png -s dpiHeight 144 -s dpiWidth 144 -z 512 512 "${SRC_PNG}" --out "${TMP_ICONSET}/icon_256x256@2x.png" >/dev/null
  sips -s format png -s dpiHeight 72 -s dpiWidth 72 -z 512 512   "${SRC_PNG}" --out "${TMP_ICONSET}/icon_512x512.png" >/dev/null
  sips -s format png -s dpiHeight 144 -s dpiWidth 144 -z 1024 1024 "${SRC_PNG}" --out "${TMP_ICONSET}/icon_512x512@2x.png" >/dev/null
  if iconutil -c icns -o "${ROOT_DIR}/desktop/build/darwin/iconfile.icns" "${TMP_ICONSET}" 2>/dev/null; then
    cp "${ROOT_DIR}/desktop/build/darwin/iconfile.icns" "${SRC_APP}/Contents/Resources/iconfile.icns"
  fi
  rm -rf "$(dirname "${TMP_ICONSET}")"
fi

rm -rf "${DEST_APP}"
cp -R "${SRC_APP}" "${DEST_APP}"
xattr -cr "${DEST_APP}" >/dev/null 2>&1 || true
codesign --force --deep --sign - "${DEST_APP}" >/dev/null 2>&1 || true
touch "${DEST_APP}" "${DEST_APP}/Contents/Info.plist" "${DEST_APP}/Contents/Resources/iconfile.icns"

LSREGISTER="/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"
if [[ -x "${LSREGISTER}" ]]; then
  "${LSREGISTER}" -f "${DEST_APP}" >/dev/null 2>&1 || true
fi

CACHE_DIR="$(getconf DARWIN_USER_CACHE_DIR 2>/dev/null || true)"
if [[ -n "${CACHE_DIR}" && -d "${CACHE_DIR}" ]]; then
  rm -rf "${CACHE_DIR}/com.apple.dock.iconcache" "${CACHE_DIR}/com.apple.iconservices" >/dev/null 2>&1 || true
fi

killall Finder >/dev/null 2>&1 || true
killall Dock >/dev/null 2>&1 || true
sleep 1

mkdir -p "${HOME}/.config/khmer-reel-studio"
printf '%s\n' "${ROOT_DIR}" > "${HOME}/.config/khmer-reel-studio/studio-root"

open "${DEST_APP}"
echo "Reinstalled ${DEST_APP} pointing to workspace ${ROOT_DIR} and refreshed macOS Dock/IconServices cache."
