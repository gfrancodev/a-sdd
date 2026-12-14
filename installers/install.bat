@echo off
rem Starts install.ps1 with the arguments given, for a console without PowerShell open.
rem The script itself checks what it downloads and asks before it writes anything.
setlocal
where pwsh >nul 2>nul && (
  pwsh -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1" %*
  exit /b %ERRORLEVEL%
)
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1" %*
exit /b %ERRORLEVEL%
