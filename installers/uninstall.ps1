<#
.SYNOPSIS
Removes the A-SDD packages that install.ps1 wrote and, when asked, the asdd binary.

.DESCRIPTION
asdd uninstall reads the manifest of each installation, removes only the files it wrote and
restores the ones it replaced. Projects keep their .sdd directory: governance, decisions,
specifications and evidence belong to the project, not to the plugin.
#>
[CmdletBinding()]
param(
    # One or more harnesses; commas separate names too, as in install.ps1.
    [string[]]$Harness = @(),
    [string]$Dir = $HOME,
    [string]$BinDir = (Join-Path $env:LOCALAPPDATA "Programs\asdd"),
    [switch]$RemoveBinary,
    [switch]$DryRun,
    [switch]$Yes
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$Targets = @("antigravity", "claude-code", "codex", "copilot", "cursor", "grok-build", "opencode", "openclaw", "zeroclaw")

function Stop-Removal([string]$Message, [int]$Code = 1) {
    [Console]::Error.WriteLine("uninstall.ps1: $Message")
    exit $Code
}

# Test-CanAsk reports whether a person can answer: not in -NonInteractive, not with the input
# redirected, and not in a session without a user.
function Test-CanAsk {
    if (-not [Environment]::UserInteractive) { return $false }
    if ([Console]::IsInputRedirected) { return $false }
    return -not ([Environment]::GetCommandLineArgs() | Where-Object { $_ -like '-NonI*' })
}

function Confirm-Step([string]$Question) {
    if ($Yes) { return $true }
    if (-not (Test-CanAsk)) { Stop-Removal "confirmation needed; pass -Yes" 77 }
    $answer = Read-Host "$Question [y/N]"
    return ($answer -eq "y" -or $answer -eq "Y")
}

function Get-RequestedHarnesses {
    $requested = @($Harness | ForEach-Object { $_ -split ',' } | ForEach-Object { $_.Trim() } | Where-Object { $_ })
    $unknown = @($requested | Where-Object { $Targets -notcontains $_ })
    if ($unknown.Count -gt 0) { Stop-Removal "unknown harness $($unknown -join ', '); known: $($Targets -join ', ')" 64 }
    return $requested
}

function Get-InstalledTargets {
    $requested = @(Get-RequestedHarnesses)
    if ($requested.Count -gt 0) { return $requested }
    return @($Targets | Where-Object { Test-Path -LiteralPath (Join-Path $Dir ".asdd-install\$_\manifest.json") })
}

function Remove-Packages([string]$Binary) {
    $installed = @(Get-InstalledTargets)
    if ($installed.Count -eq 0) { Write-Output "no A-SDD package is installed in $Dir"; return }
    foreach ($target in $installed) {
        Write-Output "== $target"
        if ($DryRun) { Write-Output "would run asdd uninstall --target $target --dir $Dir"; continue }
        if (-not (Confirm-Step "Remove the $target package from ${Dir}?")) { Write-Output "kept $target"; continue }
        & $Binary uninstall --target $target --dir $Dir
        if ($LASTEXITCODE -ne 0) { Write-Output "nothing of $target to remove" }
    }
}

function Remove-Binary([string]$Binary) {
    if (-not $RemoveBinary) { return }
    if ($DryRun) { Write-Output "would remove $Binary"; return }
    if (-not (Confirm-Step "Remove ${Binary}?")) { Write-Output "kept the binary"; return }
    Remove-Item -LiteralPath $Binary -Force
    Write-Output "removed $Binary; backups of earlier binaries, if any, stay next to it"
}

function Invoke-Main {
    Get-RequestedHarnesses | Out-Null
    if (-not (Test-Path -LiteralPath $Dir -PathType Container)) { Stop-Removal "the directory $Dir does not exist" 66 }
    $binary = Join-Path $BinDir "asdd.exe"
    if (-not (Test-Path -LiteralPath $binary)) { Stop-Removal "asdd.exe is not in $BinDir; pass -BinDir" 66 }
    Remove-Packages $binary
    Remove-Binary $binary
    Write-Output "done; the .sdd directory of each project was left as it was"
}

Invoke-Main
