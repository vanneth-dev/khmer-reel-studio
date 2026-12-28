@echo off
cd /d "%~dp0"
if exist "desktop\build\bin\Khmer Reel Studio.exe" (
  start "" "desktop\build\bin\Khmer Reel Studio.exe"
  exit /b 0
)
if exist "Khmer Reel Studio.exe" (
  start "" "Khmer Reel Studio.exe"
  exit /b 0
)
if exist "khmer-reel-studio.exe" (
  start "" cmd /c "timeout /t 2 /nobreak >nul && start http://localhost:8787"
  khmer-reel-studio.exe
  pause
  exit /b 0
)
echo Error: Khmer Reel Studio.exe not found. Please rebuild or download the Windows release.
pause
exit /b 1
