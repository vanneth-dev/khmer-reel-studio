#!/usr/bin/env bash
set -euo pipefail

REPO="${REPO:-vanneth-dev/khmer-reel-studio}"
VERSION="${VERSION:-latest}"
ASSET="khmer-reel-studio-linux-amd64.tar.gz"

if [[ "$(uname -s)" != "Linux" ]]; then
  echo "Error: This installer is for Linux only."
  exit 1
fi

ARCH_RAW="$(uname -m)"
if [[ "${ARCH_RAW}" != "x86_64" && "${ARCH_RAW}" != "amd64" ]]; then
  echo "Error: Unsupported Linux architecture: ${ARCH_RAW} (currently only amd64/x86_64 is published)."
  exit 1
fi

if [[ "${VERSION}" == "latest" ]]; then
  DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/${ASSET}"
else
  TAG="${VERSION#v}"
  DOWNLOAD_URL="https://github.com/${REPO}/releases/download/v${TAG}/${ASSET}"
fi

TMP_DIR="$(mktemp -d)"
cleanup() { rm -rf "${TMP_DIR}"; }
trap cleanup EXIT

ARCHIVE_PATH="${TMP_DIR}/${ASSET}"

echo "==> Installing Khmer Reel Studio (${VERSION}, Linux amd64)..."
echo "    Downloading ${ASSET}..."
if ! curl -fL --progress-bar "${DOWNLOAD_URL}" -o "${ARCHIVE_PATH}"; then
  echo "Error: Failed to download ${DOWNLOAD_URL}"
  exit 1
fi

echo "==> Extracting application..."
tar -xzf "${ARCHIVE_PATH}" -C "${TMP_DIR}"

BIN_DIR="${HOME}/.local/bin"
ICON_DIR="${HOME}/.local/share/icons/hicolor/256x256/apps"
APP_DIR="${HOME}/.local/share/applications"

mkdir -p "${BIN_DIR}" "${ICON_DIR}" "${APP_DIR}"

echo "==> Stopping any running Khmer Reel Studio..."
pkill -f "khmer-reel-studio" >/dev/null 2>&1 || true
pkill -f "Khmer Reel Studio" >/dev/null 2>&1 || true
sleep 0.5

if [[ -f "${TMP_DIR}/Khmer Reel Studio" ]]; then
  install -m 755 "${TMP_DIR}/Khmer Reel Studio" "${BIN_DIR}/khmer-reel-studio"
elif [[ -f "${TMP_DIR}/khmer-reel-studio" ]]; then
  install -m 755 "${TMP_DIR}/khmer-reel-studio" "${BIN_DIR}/khmer-reel-studio"
else
  echo "Error: Could not find Khmer Reel Studio binary inside downloaded archive."
  exit 1
fi

if [[ -f "${TMP_DIR}/icon.png" ]]; then
  install -m 644 "${TMP_DIR}/icon.png" "${ICON_DIR}/khmer-reel-studio.png"
fi

cat > "${APP_DIR}/khmer-reel-studio.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Khmer Reel Studio
Comment=Local AI Video, Khmer Voice TTS & Publishing Studio
Exec=${BIN_DIR}/khmer-reel-studio
Icon=khmer-reel-studio
Terminal=false
Categories=AudioVideo;Video;
StartupWMClass=Khmer Reel Studio
EOF

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "${APP_DIR}" >/dev/null 2>&1 || true
fi

echo "==> Done! Installed to ${BIN_DIR}/khmer-reel-studio"
echo "    Launch from your app menu or run: khmer-reel-studio"
