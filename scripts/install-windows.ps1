# One-line Windows installer for Khmer Reel Studio.
# Optional environment variables:
#   $env:REPO    = "vanneth-dev/khmer-reel-studio"
#   $env:VERSION = "latest"   # or e.g. "1.0.0"

$ErrorActionPreference = "Stop"

$Repo    = if ($env:REPO) { $env:REPO } else { "vanneth-dev/khmer-reel-studio" }
$Version = if ($env:VERSION) { $env:VERSION } else { "latest" }
$Asset   = "khmer-reel-studio-windows-amd64.zip"

$Base = "https://github.com/" + $Repo + "/releases"
if ($Version -eq "latest") {
    $DownloadUrl = $Base + "/latest/download/" + $Asset
} else {
    $Tag = $Version.TrimStart("v")
    $DownloadUrl = $Base + "/download/v" + $Tag + "/" + $Asset
}

$TmpDir  = Join-Path ([System.IO.Path]::GetTempPath()) ("khmer-reel-studio-" + [guid]::NewGuid().ToString("N"))
$ZipPath = Join-Path $TmpDir $Asset
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null

try {
    Write-Host "==> Installing Khmer Reel Studio ($Version, Windows amd64)..."
    Write-Host "    Downloading $Asset..."
    Invoke-WebRequest -Uri $DownloadUrl -OutFile $ZipPath -UseBasicParsing

    Write-Host "==> Extracting application..."
    $ExtractDir = Join-Path $TmpDir "extracted"
    Expand-Archive -Path $ZipPath -DestinationPath $ExtractDir -Force

    $SrcExe = Join-Path $ExtractDir "Khmer Reel Studio.exe"
    if (-not (Test-Path $SrcExe)) {
        $Found = Get-ChildItem -Path $ExtractDir -Filter "*.exe" -Recurse | Select-Object -First 1
        if ($Found) { $SrcExe = $Found.FullName }
    }
    if (-not (Test-Path $SrcExe)) {
        throw "Could not find Khmer Reel Studio.exe inside downloaded archive."
    }

    $InstallDir      = Join-Path $env:LOCALAPPDATA "Programs\Khmer Reel Studio"
    $InstalledExe    = Join-Path $InstallDir "Khmer Reel Studio.exe"
    $UninstallScript = Join-Path $InstallDir "Uninstall.ps1"

    Write-Host "==> Stopping any running Khmer Reel Studio..."
    Stop-Process -Name "Khmer Reel Studio" -Force -ErrorAction SilentlyContinue
    Start-Sleep -Milliseconds 500

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    Copy-Item -Path $SrcExe -Destination $InstalledExe -Force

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
    Set-ItemProperty -Path $RegPath -Name "DisplayVersion" -Value ($Version.TrimStart("v"))
    Set-ItemProperty -Path $RegPath -Name "Publisher" -Value "Khmer Reel Studio"
    Set-ItemProperty -Path $RegPath -Name "DisplayIcon" -Value "$InstalledExe,0"
    Set-ItemProperty -Path $RegPath -Name "InstallLocation" -Value $InstallDir
    Set-ItemProperty -Path $RegPath -Name "EstimatedSize" -Value $sizeKB -Type DWord
    Set-ItemProperty -Path $RegPath -Name "NoModify" -Value 1 -Type DWord
    Set-ItemProperty -Path $RegPath -Name "NoRepair" -Value 1 -Type DWord
    Set-ItemProperty -Path $RegPath -Name "UninstallString" -Value "powershell.exe -NoProfile -ExecutionPolicy Bypass -File `"$UninstallScript`""

    Write-Host "==> Done! Launching Khmer Reel Studio..."
    Start-Process -FilePath $InstalledExe
} finally {
    Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
