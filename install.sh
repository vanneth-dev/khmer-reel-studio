#!/bin/bash
set -e

DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$DIR"

export PATH="/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin:$HOME/.cargo/bin:$HOME/.local/bin:$PATH"

echo "=== Khmer Reel Studio — Easy Open-Source Setup (No Docker Required) ==="

if ! command -v ffmpeg >/dev/null 2>&1; then
  if command -v brew >/dev/null 2>&1; then
    echo "Installing FFmpeg..."
    brew install ffmpeg
  else
    echo "Note: FFmpeg not found. Install FFmpeg to render videos."
  fi
fi

if [ -d "./frontend" ] && command -v npm >/dev/null 2>&1; then
  echo "Building Studio Web Interface..."
  (cd frontend && npm install --no-audit --no-fund && npm run build)
fi

if command -v go >/dev/null 2>&1; then
  echo "Building Studio Native Engine..."
  go build -o khmer-reel-studio ./cmd/server
fi

chmod +x "$DIR/Start Khmer Reel Studio.command" "$DIR/install.sh"

echo ""
echo "Setup complete!"
echo "Double-click 'Start Khmer Reel Studio.command' (or run './khmer-reel-studio') to open http://localhost:8787"
echo "All settings & encrypted keys are configured visually inside the dashboard at /settings (no .env editing needed)."
