#!/usr/bin/env bash
set -euo pipefail

DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$DIR"

export PATH="/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin:$HOME/go/bin:$HOME/.cargo/bin:$HOME/.local/bin:$PATH"

OS_NAME="$(uname -s)"
echo "=== Khmer Reel Studio — Complete Setup & Desktop Install ==="

# On macOS, delegate directly to the complete macOS build + deps + /Applications installer
if [[ "$OS_NAME" == "Darwin" ]] && [[ -x "$DIR/scripts/reinstall-mac-app.sh" ]]; then
  exec "$DIR/scripts/reinstall-mac-app.sh" "$@"
fi

# On Linux, delegate directly to the complete Linux build + deps + desktop installer
if [[ "$OS_NAME" == "Linux" ]] && [[ -x "$DIR/scripts/install-linux-app.sh" ]]; then
  exec "$DIR/scripts/install-linux-app.sh" "$@"
fi

# Generic fallback
if ! command -v ffmpeg >/dev/null 2>&1; then
  if command -v brew >/dev/null 2>&1; then
    echo "Installing FFmpeg..."
    brew install ffmpeg
  else
    echo "Note: FFmpeg not found. Install FFmpeg to render videos."
  fi
fi

if command -v python3 >/dev/null 2>&1; then
  if [[ ! -x "$DIR/.venv/bin/python3" ]]; then
    echo "Creating Python virtual environment (.venv)..."
    python3 -m venv "$DIR/.venv"
  fi
  if ! "$DIR/.venv/bin/python3" -c "import edge_tts" >/dev/null 2>&1; then
    echo "Installing edge-tts in .venv..."
    "$DIR/.venv/bin/pip" install --quiet --upgrade pip edge-tts
  fi
fi

if [[ -d "./frontend" ]] && command -v npm >/dev/null 2>&1; then
  echo "Building Studio Web Interface..."
  (cd frontend && npm install --no-audit --no-fund && npm run build)
fi

if command -v go >/dev/null 2>&1; then
  echo "Building Studio Native Engine..."
  go build -o gemini-tts-studio ./cmd/server
fi

chmod +x "$DIR/Start Khmer Reel Studio.command" "$DIR/install.sh" 2>/dev/null || true

echo ""
echo "Setup complete! Run './gemini-tts-studio' to open http://localhost:8787"
