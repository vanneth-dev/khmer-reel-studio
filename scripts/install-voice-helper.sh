#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

export PATH="/opt/homebrew/bin:/usr/local/bin:$HOME/.local/bin:$PATH"

echo "[1/4] Cloning Seed-VC into tools/seed-vc..."
mkdir -p tools studio/voice-refs
if [ ! -d "tools/seed-vc/.git" ]; then
  git clone --depth 1 https://github.com/Plachtaa/seed-vc.git tools/seed-vc
else
  echo "  -> tools/seed-vc already exists."
fi

echo "[2/4] Creating isolated Python 3.10 environment (.venv-vc)..."
if command -v uv >/dev/null 2>&1; then
  uv venv --python 3.10 .venv-vc
  PIP_INSTALL="uv pip install --python .venv-vc/bin/python"
else
  PY310="$(command -v python3.10 || command -v python3.11 || command -v python3)"
  "$PY310" -m venv .venv-vc
  PIP_INSTALL=".venv-vc/bin/pip install"
fi

echo "[3/4] Installing Seed-VC inference dependencies (PyTorch, Transformers, Librosa)..."
$PIP_INSTALL \
  torch torchaudio \
  numpy==1.26.4 scipy==1.13.1 librosa==0.10.2 soundfile==0.12.1 \
  "huggingface-hub>=0.28.1" munch==4.0.0 einops==0.8.0 \
  transformers==4.46.3 accelerate pyyaml hydra-core==1.3.2 pydub==0.25.1 \
  descript-audio-codec==1.0.0

echo "[4/4] Verifying Seed-VC environment..."
.venv-vc/bin/python -c "import torch, torchaudio, librosa, transformers, huggingface_hub, munch, einops; print('Seed-VC helper ready! mps=' + str(torch.backends.mps.is_available()) + ' cuda=' + str(torch.cuda.is_available()))"
echo ""
echo "Done! Drop a clean 5-15 second native Khmer voice clip (.wav or .mp3) into:"
echo "  $ROOT_DIR/studio/voice-refs/"
echo "or upload it directly in Khmer Reel Studio -> Voice TTS -> Human Voice Clone (Seed-VC)."
