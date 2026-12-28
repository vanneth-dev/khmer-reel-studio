@echo off
cd /d "%~dp0"
set "STUDIO_ROOT=%~dp0"
if not exist "desktop\build\bin\Khmer Reel Studio.exe" (
  echo Error: desktop\build\bin\Khmer Reel Studio.exe not found.
  echo Please rebuild from the desktop folder.
  pause
  exit /b 1
)
start "" "desktop\build\bin\Khmer Reel Studio.exe"
