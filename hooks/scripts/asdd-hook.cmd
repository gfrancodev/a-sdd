@echo off
rem A-SDD hook entry for cmd.exe.
rem
rem It finds the asdd binary and forwards the hook call of a harness to it: the arguments
rem as they came and the payload on the standard input. It decides nothing. The runtime
rem (asdd hook dispatch) reads the payload and answers in the protocol of the harness.
rem
rem The binary is looked up in this order: the ASDD_BIN variable, the bin directory of the
rem plugin, the PATH. When it is missing, the script prints a message for the harness on the
rem standard error and ends with exit code 1. No harness reads 1 as "allow".
setlocal EnableExtensions DisableDelayedExpansion

set "ASDD_BINARY="
call :find_binary
if not defined ASDD_BINARY goto :missing_binary

"%ASDD_BINARY%" hook dispatch %*
exit /b %ERRORLEVEL%

:find_binary
if defined ASDD_BIN if exist "%ASDD_BIN%" (
  set "ASDD_BINARY=%ASDD_BIN%"
  exit /b 0
)
if exist "%~dp0..\..\bin\asdd.exe" (
  set "ASDD_BINARY=%~dp0..\..\bin\asdd.exe"
  exit /b 0
)
for %%I in (asdd.exe) do if not "%%~$PATH:I"=="" set "ASDD_BINARY=%%~$PATH:I"
exit /b 0

:missing_binary
>&2 echo A-SDD: the asdd binary was not found, so this hook did not run and nothing was judged.
>&2 echo A-SDD: set ASDD_BIN, place asdd.exe in "%~dp0..\..\bin", or put asdd on the PATH.
exit /b 1
