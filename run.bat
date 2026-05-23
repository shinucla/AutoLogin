@echo off
cd /d "%~dp0"
if not exist config.json (
  echo config.json not found in %~dp0
  echo Copy config.json.example to config.json and edit it.
  pause
  exit /b 1
)
if /i "%~1"=="coord" (
  autologin.exe -coord
  pause
  exit /b %errorlevel%
)
autologin.exe -validate
if errorlevel 1 (
  pause
  exit /b 1
)
autologin.exe
pause
