@echo off
rem Starts install.ps1 with the arguments given, for a console without PowerShell open.
rem The script itself checks what it downloads and asks before it writes anything.
rem No parenthesized block: inside one, cmd expands ERRORLEVEL before the installer runs.
setlocal
where pwsh >nul 2>nul
if errorlevel 1 goto windows_powershell
pwsh -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1" %*
exit /b %ERRORLEVEL%

:windows_powershell
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0install.ps1" %*
exit /b %ERRORLEVEL%
