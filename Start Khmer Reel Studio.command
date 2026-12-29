#!/bin/bash
set -e

DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$DIR"

export PATH="/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin:$HOME/.cargo/bin:$HOME/.local/bin:$PATH"

echo "=================================================="
echo "  Khmer Reel Studio — Desktop App (No Docker)"
echo "=================================================="

if [ ! -x "./khmer-reel-studio" ]; then
  if command -v go >/dev/null 2>&1; then
    echo "Building studio engine..."
    go build -o khmer-reel-studio ./cmd/server
  else
    echo "Error: khmer-reel-studio binary not found. Run ./scripts/install-mac.sh first."
    exit 1
  fi
fi

CHROME_BIN="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
(
  for _ in $(seq 1 30); do
    if curl -fsS "http://localhost:8787/api/config" >/dev/null 2>&1; then
      if [ -x "$CHROME_BIN" ]; then
        "$CHROME_BIN" --app="http://localhost:8787" --window-size=1360,880 >/dev/null 2>&1 &
      else
        open "http://localhost:8787"
      fi
      exit 0
    fi
    sleep 0.5
  done
) &

echo "Launching Khmer Reel Studio Desktop App (http://localhost:8787)..."
echo "Keep this window open while using Khmer Reel Studio (Ctrl+C to stop)."
./khmer-reel-studio
