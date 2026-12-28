#!/usr/bin/env bash
set -euo pipefail

# Complete Linux setup & native Desktop App installer for Khmer Reel Studio.
# Installs runtime deps (edge-tts, checks FFmpeg), builds frontend + Go server + Linux desktop binary,
# and installs to ~/.local/bin, ~/.local/share/icons, and ~/.local/share/applications.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export PATH="/usr/local/go/bin:${HOME}/go/bin:${HOME}/.local/bin:${PATH}"

SRC_BIN="${ROOT_DIR}/desktop/build/bin/Khmer Reel Studio"
SRC_ICON="${ROOT_DIR}/desktop/build/appicon.png"

SKIP_BUILD=0
SKIP_DEPS=0
for arg in "$@"; do
  case "$arg" in
    --skip-build) SKIP_BUILD=1 ;;
    --skip-deps)  SKIP_DEPS=1 ;;
    *)
      echo "Unknown option: $arg"
      echo "Usage: $0 [--skip-build] [--skip-deps]"
      exit 1
      ;;
  esac
done

cd "${ROOT_DIR}"

echo "=== Khmer Reel Studio — Complete Linux Build & Install ==="

if [[ "${SKIP_DEPS}" -eq 0 ]]; then
  echo "[1/4] Checking runtime dependencies (FFmpeg, Python edge-tts)..."
  if ! command -v ffmpeg >/dev/null 2>&1 && [[ ! -x "${ROOT_DIR}/studio/bin/ffmpeg" ]]; then
    echo "  -> Warning: FFmpeg not found. Install it with: sudo apt install -y ffmpeg"
  else
    echo "  -> FFmpeg: OK"
  fi

  if command -v python3 >/dev/null 2>&1; then
    if [[ ! -x "${ROOT_DIR}/.venv/bin/python3" ]]; then
      echo "  -> Creating Python virtual environment (.venv)..."
      python3 -m venv "${ROOT_DIR}/.venv"
    fi
    if ! "${ROOT_DIR}/.venv/bin/python3" -c "import edge_tts" >/dev/null 2>&1; then
      echo "  -> Installing edge-tts in .venv..."
      "${ROOT_DIR}/.venv/bin/pip" install --quiet --upgrade pip edge-tts
    else
      echo "  -> Python .venv + edge-tts: OK"
    fi
  else
    echo "  -> Warning: python3 not found; Free Native Khmer edge-tts voices will be unavailable."
  fi
fi

if [[ "${SKIP_BUILD}" -eq 0 ]]; then
  if [[ -d "${ROOT_DIR}/frontend" ]] && command -v npm >/dev/null 2>&1; then
    echo "[2/4] Building Studio Web UI..."
    if [[ ! -d "${ROOT_DIR}/frontend/node_modules" ]]; then
      (cd "${ROOT_DIR}/frontend" && npm install --no-audit --no-fund)
    fi
    (cd "${ROOT_DIR}/frontend" && npm run build)
  fi

  echo "[3/4] Building Go server & Linux desktop binaries..."
  go build -o "${ROOT_DIR}/gemini-tts-studio" ./cmd/server
  mkdir -p "${ROOT_DIR}/desktop/build/bin"
  (cd "${ROOT_DIR}/desktop" && go build -tags "desktop,production" -ldflags "-w -s" -o "build/bin/Khmer Reel Studio" .)
fi

if [[ ! -f "${SRC_BIN}" ]]; then
  echo "Linux desktop binary not found at ${SRC_BIN}. Run without --skip-build."
  exit 1
fi

echo "[4/4] Installing launcher & desktop entry..."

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

echo "Done! Installed Khmer Reel Studio to ${BIN_DIR}/khmer-reel-studio (workspace: ${ROOT_DIR})."
