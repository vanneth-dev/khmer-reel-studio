#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
export PATH="/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin:$PATH"

OUT_DIR="dist/releases"
mkdir -p "$OUT_DIR"

echo "1/2 Building frontend bundle..."
(cd frontend && npm run build)

echo "2/2 Cross-compiling native Go binaries (zero runtime dependencies)..."
TARGETS=(
  "darwin arm64 khmer-reel-studio-macos-apple-silicon"
  "darwin amd64 khmer-reel-studio-macos-intel"
  "windows amd64 khmer-reel-studio-windows-x64.exe"
  "linux amd64 khmer-reel-studio-linux-x64"
)

for entry in "${TARGETS[@]}"; do
  read -r GOOS GOARCH BIN_NAME <<< "$entry"
  echo "  -> $GOOS/$GOARCH ($BIN_NAME)"
  CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" go build -ldflags="-s -w" -o "$OUT_DIR/$BIN_NAME" ./cmd/server
done

echo "Done! Native binaries ready in $OUT_DIR"
ls -lh "$OUT_DIR"
