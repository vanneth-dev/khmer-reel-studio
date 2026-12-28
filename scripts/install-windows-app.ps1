# Install Khmer Reel Studio as a native Windows Desktop App
# Installs to %LOCALAPPDATA%\Programs\Khmer Reel Studio\
# Registers Start Menu shortcut, Desktop shortcut, and Windows Installed Apps entry.

$ErrorActionPreference = "Stop"

$RepoRoot = Split-Path -Parent $PSScriptRoot
$SourceExe = Join-Path $RepoRoot "desktop\build\bin\Khmer Reel Studio.exe"
if (-not (Test-Path $SourceExe)) {
    throw "Built binary not found at $SourceExe. Build the desktop app first."
}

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
