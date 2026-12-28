# Complete Windows build & native Desktop App installer for Khmer Reel Studio.
# Installs runtime deps (Python .venv + edge-tts, checks FFmpeg), builds frontend + Go server + Windows desktop .exe,
# installs to %LOCALAPPDATA%\Programs\Khmer Reel Studio\, and registers Start Menu, Desktop shortcut & Installed Apps.

param(
    [switch]$SkipBuild,
    [switch]$SkipDeps
)

$ErrorActionPreference = "Stop"

$RepoRoot = Split-Path -Parent $PSScriptRoot
$SourceExe = Join-Path $RepoRoot "desktop\build\bin\Khmer Reel Studio.exe"

Write-Host "=== Khmer Reel Studio — Complete Windows Build & Install ==="

if (-not $SkipDeps) {
    Write-Host "[1/4] Checking runtime dependencies (FFmpeg, Python edge-tts)..."

    $ffmpegCmd = Get-Command ffmpeg -ErrorAction SilentlyContinue
    $localFFmpeg = Join-Path $RepoRoot "studio\bin\ffmpeg.exe"
    if (-not $ffmpegCmd -and -not (Test-Path $localFFmpeg)) {
        Write-Host "  -> Note: FFmpeg not found in PATH. The app can auto-download it on first run, or install via: winget install Gyan.FFmpeg"
    } else {
        Write-Host "  -> FFmpeg: OK"
    }

    $venvPy = Join-Path $RepoRoot ".venv\Scripts\python.exe"
    $venvPip = Join-Path $RepoRoot ".venv\Scripts\pip.exe"
    $sysPy = Get-Command python -ErrorAction SilentlyContinue
    if (-not $sysPy) { $sysPy = Get-Command py -ErrorAction SilentlyContinue }

    if ($sysPy) {
        if (-not (Test-Path $venvPy)) {
            Write-Host "  -> Creating Python virtual environment (.venv)..."
            if ($sysPy.Name -eq "py.exe") {
                & py -3 -m venv (Join-Path $RepoRoot ".venv")
            } else {
                & $sysPy.Source -m venv (Join-Path $RepoRoot ".venv")
            }
        }
        $hasEdge = $false
        try {
            & $venvPy -c "import edge_tts" 2>$null
            if ($LASTEXITCODE -eq 0) { $hasEdge = $true }
        } catch {}
        if (-not $hasEdge) {
            Write-Host "  -> Installing edge-tts in .venv (Free Native Khmer Neural TTS)..."
            & $venvPip install --quiet --upgrade pip edge-tts
        } else {
            Write-Host "  -> Python .venv + edge-tts: OK"
        }
    } else {
        Write-Host "  -> Warning: Python not found; Free Native Khmer edge-tts voices will be unavailable."
    }
}

if (-not $SkipBuild) {
    $npmCmd = Get-Command npm -ErrorAction SilentlyContinue
    $frontendDir = Join-Path $RepoRoot "frontend"
    if ($npmCmd -and (Test-Path $frontendDir)) {
        Write-Host "[2/4] Building Studio Web UI..."
        Push-Location $frontendDir
        try {
            if (-not (Test-Path (Join-Path $frontendDir "node_modules"))) {
                & npm install --no-audit --no-fund
            }
            & npm run build
        } finally {
            Pop-Location
        }
    }

    Write-Host "[3/4] Building Go server & Windows Desktop App..."
    Push-Location $RepoRoot
    try {
        & go build -o (Join-Path $RepoRoot "gemini-tts-studio.exe") ./cmd/server
    } finally {
        Pop-Location
    }

    Push-Location (Join-Path $RepoRoot "desktop")
    try {
        $wailsCmd = Get-Command wails -ErrorAction SilentlyContinue
        if ($wailsCmd) {
            & wails build -clean -skipbindings -s -o "Khmer Reel Studio.exe"
        } else {
            New-Item -ItemType Directory -Path (Join-Path $RepoRoot "desktop\build\bin") -Force | Out-Null
            & go build -tags "desktop,production" -ldflags "-H windowsgui -w -s" -o "build\bin\Khmer Reel Studio.exe" .
        }
    } finally {
        Pop-Location
    }
}

if (-not (Test-Path $SourceExe)) {
    throw "Built binary not found at $SourceExe. Run without -SkipBuild to build it."
}

Write-Host "[4/4] Installing to %LOCALAPPDATA%\Programs\Khmer Reel Studio\..."

$InstallDir = Join-Path $env:LOCALAPPDATA "Programs\Khmer Reel Studio"
$InstalledExe = Join-Path $InstallDir "Khmer Reel Studio.exe"
$UninstallScript = Join-Path $InstallDir "Uninstall.ps1"

# Stop running instance before replacing binary
Stop-Process -Name "Khmer Reel Studio" -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 500

New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Copy-Item -Path $SourceExe -Destination $InstalledExe -Force

# Save studio-root pointer so the installed app always loads your workspace/projects
$ConfigDir = Join-Path $env:USERPROFILE ".config\khmer-reel-studio"
New-Item -ItemType Directory -Path $ConfigDir -Force | Out-Null
Set-Content -Path (Join-Path $ConfigDir "studio-root") -Value $RepoRoot -NoNewline

# Write clean uninstaller script
@"
Stop-Process -Name "Khmer Reel Studio" -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 400
Remove-Item -LiteralPath "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Khmer Reel Studio.lnk" -Force -ErrorAction SilentlyContinue
Remove-Item -LiteralPath "$([Environment]::GetFolderPath('Desktop'))\Khmer Reel Studio.lnk" -Force -ErrorAction SilentlyContinue
Remove-Item -Path "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\KhmerReelStudio" -Force -ErrorAction SilentlyContinue
Remove-Item -LiteralPath "$InstallDir" -Recurse -Force -ErrorAction SilentlyContinue
"@ | Set-Content -Path $UninstallScript -Encoding UTF8

# Create Start Menu & Desktop shortcuts
$ws = New-Object -ComObject WScript.Shell
$shortcuts = @(
    (Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\Khmer Reel Studio.lnk"),
    (Join-Path ([Environment]::GetFolderPath("Desktop")) "Khmer Reel Studio.lnk")
)
foreach ($lnk in $shortcuts) {
    $sc = $ws.CreateShortcut($lnk)
    $sc.TargetPath = $InstalledExe
    $sc.WorkingDirectory = $InstallDir
    $sc.IconLocation = "$InstalledExe,0"
    $sc.Description = "Khmer Reel Studio — Local AI Video, Voice & Publishing Studio"
    $sc.Save()
}

# Register in Windows Settings -> Apps -> Installed Apps (HKCU, no admin needed)
$RegPath = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\KhmerReelStudio"
New-Item -Path $RegPath -Force | Out-Null
$sizeKB = [int]((Get-Item $InstalledExe).Length / 1KB)
Set-ItemProperty -Path $RegPath -Name "DisplayName" -Value "Khmer Reel Studio"
Set-ItemProperty -Path $RegPath -Name "DisplayVersion" -Value "1.0.1"
Set-ItemProperty -Path $RegPath -Name "Publisher" -Value "Khmer Reel Studio"
Set-ItemProperty -Path $RegPath -Name "DisplayIcon" -Value "$InstalledExe,0"
Set-ItemProperty -Path $RegPath -Name "InstallLocation" -Value $InstallDir
Set-ItemProperty -Path $RegPath -Name "EstimatedSize" -Value $sizeKB -Type DWord
Set-ItemProperty -Path $RegPath -Name "NoModify" -Value 1 -Type DWord
Set-ItemProperty -Path $RegPath -Name "NoRepair" -Value 1 -Type DWord
Set-ItemProperty -Path $RegPath -Name "UninstallString" -Value "powershell.exe -NoProfile -ExecutionPolicy Bypass -File `"$UninstallScript`""

Write-Output "INSTALLED=$InstalledExe"
