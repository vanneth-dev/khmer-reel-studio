$ErrorActionPreference = "Stop"

$RootDir = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $RootDir

Write-Host "[1/4] Cloning Seed-VC into tools\seed-vc..." -ForegroundColor Cyan
New-Item -ItemType Directory -Force -Path "tools", "studio\voice-refs" | Out-Null
if (-not (Test-Path "tools\seed-vc\.git")) {
    git clone --depth 1 https://github.com/Plachtaa/seed-vc.git tools\seed-vc
} else {
    Write-Host "  -> tools\seed-vc already exists."
}

Write-Host "[2/4] Creating isolated Python 3.10 environment (.venv-vc)..." -ForegroundColor Cyan
$UseUv = [bool](Get-Command uv -ErrorAction SilentlyContinue)
if ($UseUv) {
    uv venv --python 3.10 .venv-vc
} else {
    $PyBin = (Get-Command py -ErrorAction SilentlyContinue)
    if ($PyBin) {
        py -3.10 -m venv .venv-vc
    } else {
        python -m venv .venv-vc
    }
}

Write-Host "[3/4] Installing Seed-VC inference dependencies..." -ForegroundColor Cyan
$HasNvidia = [bool](Get-Command nvidia-smi -ErrorAction SilentlyContinue)
if ($UseUv) {
    if ($HasNvidia) {
        uv pip install --python .venv-vc\Scripts\python.exe torch torchaudio --index-url https://download.pytorch.org/whl/cu121
    } else {
        uv pip install --python .venv-vc\Scripts\python.exe torch torchaudio
    }
    uv pip install --python .venv-vc\Scripts\python.exe `
        numpy==1.26.4 scipy==1.13.1 librosa==0.10.2 soundfile==0.12.1 `
        "huggingface-hub>=0.28.1" munch==4.0.0 einops==0.8.0 `
        transformers==4.46.3 accelerate pyyaml hydra-core==1.3.2 pydub==0.25.1 `
        descript-audio-codec==1.0.0
} else {
    if ($HasNvidia) {
        .\.venv-vc\Scripts\pip.exe install torch torchaudio --index-url https://download.pytorch.org/whl/cu121
    } else {
        .\.venv-vc\Scripts\pip.exe install torch torchaudio
    }
    .\.venv-vc\Scripts\pip.exe install `
        numpy==1.26.4 scipy==1.13.1 librosa==0.10.2 soundfile==0.12.1 `
        "huggingface-hub>=0.28.1" munch==4.0.0 einops==0.8.0 `
        transformers==4.46.3 accelerate pyyaml hydra-core==1.3.2 pydub==0.25.1 `
        descript-audio-codec==1.0.0
}

Write-Host "[4/4] Verifying Seed-VC environment..." -ForegroundColor Cyan
.\.venv-vc\Scripts\python.exe -c "import torch, torchaudio, librosa, transformers, huggingface_hub, munch, einops; print('Seed-VC helper ready! cuda=' + str(torch.cuda.is_available()))"
Write-Host ""
Write-Host "Done! Upload a 5-15 second native Khmer voice clip in Voice TTS -> Human Voice Clone (Seed-VC)." -ForegroundColor Green
