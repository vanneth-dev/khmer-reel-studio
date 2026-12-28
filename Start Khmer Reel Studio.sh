#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
export PATH="/usr/local/go/bin:/usr/local/bin:$HOME/.cargo/bin:$PATH"

echo "Starting Khmer Reel Studio..."

if [ ! -x "./khmer-reel-studio" ]; then
  if command -v go >/dev/null 2>&1; then
    echo "Building native studio binary (first time only)..."
    go build -o khmer-reel-studio ./cmd/server
  else
    echo "Prebuilt binary missing and Go is not installed. Download a release or install Go from https://go.dev/dl/"
    exit 1
  fi
fi

if ! curl -sf http://localhost:8787/api/settings >/dev/null 2>&1; then
  nohup ./khmer-reel-studio > studio/studio-server.log 2>&1 &
  for _ in $(seq 1 30); do
    if curl -sf http://localhost:8787/api/settings >/dev/null 2>&1; then
      break
    fi
    sleep 0.3
  done
fi

for browser in google-chrome google-chrome-stable chromium chromium-browser brave-browser microsoft-edge; do
  if command -v "$browser" >/dev/null 2>&1; then
    nohup "$browser" --app=http://localhost:8787 --window-size=1360,880 >/dev/null 2>&1 &
    exit 0
  fi
done

if command -v xdg-open >/dev/null 2>&1; then
  xdg-open http://localhost:8787 >/dev/null 2>&1 &
fi
