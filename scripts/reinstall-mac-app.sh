#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export PATH="/opt/homebrew/bin:/usr/local/bin:/usr/local/go/bin:${HOME}/go/bin:${HOME}/.local/bin:${PATH}"

APP_NAME="Khmer Reel Studio.app"
SRC_APP="${ROOT_DIR}/${APP_NAME}"
DEST_APP="/Applications/${APP_NAME}"
SRC_PNG="${ROOT_DIR}/desktop/build/appicon.png"

SKIP_BUILD=0
SKIP_DEPS=0
UPGRADE_DEPS=0
NO_LAUNCH=0

for arg in "$@"; do
  case "$arg" in
    --skip-build)   SKIP_BUILD=1 ;;
    --skip-deps)    SKIP_DEPS=1 ;;
    --upgrade-deps) UPGRADE_DEPS=1 ;;
    --no-launch)    NO_LAUNCH=1 ;;
    *)
      echo "Unknown option: $arg"
      echo "Usage: $0 [--skip-build] [--skip-deps] [--upgrade-deps] [--no-launch]"
      exit 1
      ;;
  esac
done

cd "${ROOT_DIR}"

echo "=== Khmer Reel Studio — Complete macOS Build & Install ==="

# 1. Install & verify all runtime dependencies (FFmpeg, Python .venv + edge-tts, Wails CLI)
if [[ "${SKIP_DEPS}" -eq 0 ]]; then
  echo "[1/5] Checking runtime dependencies (FFmpeg, Python edge-tts, Wails)..."

  if ! command -v ffmpeg >/dev/null 2>&1 && [[ ! -x "${ROOT_DIR}/studio/bin/ffmpeg" ]]; then
    if command -v brew >/dev/null 2>&1; then
      echo "  -> Installing FFmpeg via Homebrew..."
      brew install ffmpeg
    else
      echo "  -> Warning: FFmpeg not found (install Homebrew or FFmpeg for video/audio rendering)."
    fi
  else
    echo "  -> FFmpeg: OK"
  fi

  if command -v python3 >/dev/null 2>&1; then
    if [[ ! -x "${ROOT_DIR}/.venv/bin/python3" ]]; then
      echo "  -> Creating Python virtual environment (.venv)..."
      python3 -m venv "${ROOT_DIR}/.venv"
    fi
    if [[ "${UPGRADE_DEPS}" -eq 1 ]] || ! "${ROOT_DIR}/.venv/bin/python3" -c "import edge_tts" >/dev/null 2>&1; then
      echo "  -> Installing/upgrading edge-tts in .venv (Free Native Khmer Neural TTS)..."
      "${ROOT_DIR}/.venv/bin/pip" install --quiet --upgrade pip edge-tts
    else
      echo "  -> Python .venv + edge-tts: OK"
    fi
  else
    echo "  -> Warning: python3 not found; Free Native Khmer edge-tts voices will be unavailable."
  fi

  if [[ "${SKIP_BUILD}" -eq 0 ]] && command -v go >/dev/null 2>&1 && ! command -v wails >/dev/null 2>&1; then
    echo "  -> Installing Wails CLI..."
    go install github.com/wailsapp/wails/v2/cmd/wails@latest
  fi
else
  echo "[1/5] Skipping dependency checks (--skip-deps)."
fi

# 2. Build Frontend, Go Server Binary, and macOS Desktop App
if [[ "${SKIP_BUILD}" -eq 0 ]]; then
  if [[ -d "${ROOT_DIR}/frontend" ]] && command -v npm >/dev/null 2>&1; then
    echo "[2/5] Installing frontend packages & building web UI..."
    if [[ ! -d "${ROOT_DIR}/frontend/node_modules" ]]; then
      (cd "${ROOT_DIR}/frontend" && npm install --no-audit --no-fund)
    fi
    (cd "${ROOT_DIR}/frontend" && npm run build)
  else
    echo "[2/5] Skipping frontend build (npm not found)."
  fi

  if command -v go >/dev/null 2>&1; then
    echo "[3/5] Building native Go server binary (gemini-tts-studio)..."
    go build -o "${ROOT_DIR}/gemini-tts-studio" ./cmd/server
  else
    echo "Error: go compiler not found in PATH."
    exit 1
  fi

  echo "[4/5] Building native macOS Desktop App (Khmer Reel Studio.app)..."
  if command -v wails >/dev/null 2>&1; then
    (cd "${ROOT_DIR}/desktop" && wails build -clean -skipbindings -s -o "Khmer Reel Studio")
    rm -rf "${SRC_APP}"
    cp -R "${ROOT_DIR}/desktop/build/bin/${APP_NAME}" "${SRC_APP}"
  else
    echo "Error: wails CLI not found. Install it with: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
    exit 1
  fi
else
  echo "[2/5..4/5] Skipping build (--skip-build)."
fi

if [[ ! -d "${SRC_APP}" ]]; then
  echo "App bundle not found at ${SRC_APP}. Run without --skip-build to build it."
  exit 1
fi

# 5. Install to /Applications, refresh icon & LaunchServices, persist workspace root
echo "[5/5] Installing ${APP_NAME} to /Applications..."

osascript -e 'tell application "Khmer Reel Studio" to quit' >/dev/null 2>&1 || true
pkill -f "Khmer Reel Studio" >/dev/null 2>&1 || true
pkill -f "khmer-reel-studio" >/dev/null 2>&1 || true
pkill -f "gemini-tts-studio" >/dev/null 2>&1 || true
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
elif [[ -f "${ROOT_DIR}/desktop/build/darwin/iconfile.icns" ]]; then
  cp "${ROOT_DIR}/desktop/build/darwin/iconfile.icns" "${SRC_APP}/Contents/Resources/iconfile.icns"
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

if [[ "${NO_LAUNCH}" -eq 0 ]]; then
  open "${DEST_APP}"
fi

echo "Done! Installed ${DEST_APP} with all dependencies ready (workspace: ${ROOT_DIR})."
