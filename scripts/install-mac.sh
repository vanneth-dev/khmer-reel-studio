#!/usr/bin/env bash
set -euo pipefail

REPO="${REPO:-vanneth-dev/khmer-reel-studio}"
VERSION="${VERSION:-latest}"
APP_NAME="Khmer Reel Studio.app"
DEST_APP="/Applications/${APP_NAME}"

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "Error: This installer is for macOS only."
  exit 1
fi

ARCH_RAW="$(uname -m)"
case "${ARCH_RAW}" in
  arm64)  ARCH="arm64" ;;
  x86_64) ARCH="amd64" ;;
  *)
    echo "Error: Unsupported macOS architecture: ${ARCH_RAW}"
    exit 1
    ;;
esac

ASSET="khmer-reel-studio-darwin-${ARCH}.zip"

if [[ "${VERSION}" == "latest" ]]; then
  DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/${ASSET}"
else
  TAG="${VERSION#v}"
  DOWNLOAD_URL="https://github.com/${REPO}/releases/download/v${TAG}/${ASSET}"
fi

TMP_DIR="$(mktemp -d)"
cleanup() { rm -rf "${TMP_DIR}"; }
trap cleanup EXIT

ZIP_PATH="${TMP_DIR}/${ASSET}"

echo "==> Installing Khmer Reel Studio (${VERSION}, macOS ${ARCH})..."
echo "    Downloading ${ASSET}..."
if ! curl -fL --progress-bar "${DOWNLOAD_URL}" -o "${ZIP_PATH}"; then
  echo "Error: Failed to download ${DOWNLOAD_URL}"
  exit 1
fi

echo "==> Extracting application..."
ditto -xk "${ZIP_PATH}" "${TMP_DIR}/extracted"

SRC_APP="${TMP_DIR}/extracted/${APP_NAME}"
if [[ ! -d "${SRC_APP}" ]]; then
  SRC_APP="$(find "${TMP_DIR}/extracted" -maxdepth 2 -name "*.app" -type d | head -n 1 || true)"
fi
if [[ -z "${SRC_APP}" || ! -d "${SRC_APP}" ]]; then
  echo "Error: Could not find ${APP_NAME} inside downloaded archive."
  exit 1
fi

echo "==> Stopping any running Khmer Reel Studio..."
osascript -e 'tell application "Khmer Reel Studio" to quit' >/dev/null 2>&1 || true
pkill -f "Khmer Reel Studio" >/dev/null 2>&1 || true
sleep 1

echo "==> Installing to ${DEST_APP}..."
if [[ -w "/Applications" ]]; then
  rm -rf "${DEST_APP}"
  mv "${SRC_APP}" "${DEST_APP}"
else
  sudo rm -rf "${DEST_APP}"
  sudo mv "${SRC_APP}" "${DEST_APP}"
fi

# Strip any quarantine attribute so macOS opens cleanly without Gatekeeper warning
xattr -cr "${DEST_APP}" >/dev/null 2>&1 || true

# Refresh app bundle timestamps, LaunchServices, and Dock icon cache
touch "${DEST_APP}" "${DEST_APP}/Contents/Info.plist" "${DEST_APP}/Contents/Resources/iconfile.icns" >/dev/null 2>&1 || true
LSREGISTER="/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"
if [[ -x "${LSREGISTER}" ]]; then
  "${LSREGISTER}" -f "${DEST_APP}" >/dev/null 2>&1 || true
fi
CACHE_DIR="$(getconf DARWIN_USER_CACHE_DIR 2>/dev/null || true)"
if [[ -n "${CACHE_DIR}" && -d "${CACHE_DIR}" ]]; then
  rm -rf "${CACHE_DIR}/com.apple.dock.iconcache" "${CACHE_DIR}/com.apple.iconservices" >/dev/null 2>&1 || true
fi
killall Dock >/dev/null 2>&1 || true

echo "==> Done! Launching Khmer Reel Studio..."
open "${DEST_APP}"
