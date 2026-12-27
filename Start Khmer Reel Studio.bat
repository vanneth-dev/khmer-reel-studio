@echo off
cd /d "%~dp0"
echo ==================================================
echo   Khmer Reel Studio - Starting (No Docker Needed)
echo ==================================================
if not exist "gemini-tts-studio.exe" (
  echo Error: gemini-tts-studio.exe not found. Please run install or download the Windows release.
  pause
  exit /b 1
)
start "" cmd /c "timeout /t 2 /nobreak >nul && start http://localhost:8787"
echo Opening http://localhost:8787 in your browser...
echo Keep this window open while using Khmer Reel Studio.
gemini-tts-studio.exe
pause
