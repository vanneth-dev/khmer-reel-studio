#!/usr/bin/env bash
set -euo pipefail

# Install Khmer Reel Studio as a native Linux Desktop App
# Installs binary to ~/.local/bin, icon to ~/.local/share/icons, and .desktop launcher for App Search & Dock.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SRC_BIN="${ROOT_DIR}/desktop/build/bin/Khmer Reel Studio"
SRC_ICON="${ROOT_DIR}/desktop/build/appicon.png"

if [[ ! -f "${SRC_BIN}" ]]; then
  echo "Building Linux desktop binary..."
  (cd "${ROOT_DIR}/desktop" && go build -tags "desktop,production" -ldflags "-w -s" -o "build/bin/Khmer Reel Studio" .)
fi

BIN_DIR="${HOME}/.local/bin"
ICON_DIR="${HOME}/.local/share/icons/hicolor/256x256/apps"
APP_DIR="${HOME}/.local/share/applications"
CFG_DIR="${HOME}/.config/khmer-reel-studio"

mkdir -p "${BIN_DIR}" "${ICON_DIR}" "${APP_DIR}" "${CFG_DIR}"

pkill -f "khmer-reel-studio" >/dev/null 2>&1 || true
sleep 0.5

cp -f "${SRC_BIN}" "${BIN_DIR}/khmer-reel-studio"
chmod +x "${BIN_DIR}/khmer-reel-studio"

if [[ -f "${SRC_ICON}" ]]; then
  cp -f "${SRC_ICON}" "${ICON_DIR}/khmer-reel-studio.png"
fi

printf '%s\n' "${ROOT_DIR}" > "${CFG_DIR}/studio-root"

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

echo "Installed Khmer Reel Studio to ${BIN_DIR}/khmer-reel-studio (workspace: ${ROOT_DIR})"
