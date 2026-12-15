<#
.SYNOPSIS
Installs the asdd runtime and the A-SDD package of the harnesses found on this machine.

.DESCRIPTION
The binary comes from a release, checked against its SHA256SUMS, or is built from a source
directory with Go. Each harness package is first shown with a dry run and written only after the
person confirms, through asdd install, which keeps a backup of every file it replaces and a
manifest that uninstall.ps1 reads. Nothing downloaded runs before its checksum passes.
#>
[CmdletBinding()]
param(
    [string]$Version = "",
    [ValidatePattern('^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$')]
    [string]$Repository = "gfrancodev/a-sdd",
    [string]$FromSource = "",
    [string]$BinDir = (Join-Path $env:LOCALAPPDATA "Programs\asdd"),
    # One or more harnesses. Through -File or install.bat a list arrives as one text, so commas
    # separate names too; every name is checked against the known harnesses.
    [string[]]$Harness = @(),
    [ValidateSet("user", "project")]
    [string]$Scope = "user",
    [string]$Project = "",
    [switch]$DryRun,
    [switch]$Yes
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$HarnessExecutables = [ordered]@{
    "antigravity" = "agy"; "claude-code" = "claude"; "codex" = "codex"; "copilot" = "copilot"; "cursor" = "cursor-agent"
    "grok-build" = "grok"; "opencode" = "opencode"; "openclaw" = "openclaw"; "zeroclaw" = "zeroclaw"
}

function Stop-Installation([string]$Message, [int]$Code = 1) {
    [Console]::Error.WriteLine("install.ps1: $Message")
    exit $Code
}

function Get-RequestedHarnesses {
    $requested = @($Harness | ForEach-Object { $_ -split ',' } | ForEach-Object { $_.Trim() } | Where-Object { $_ })
    $unknown = @($requested | Where-Object { -not $HarnessExecutables.Contains($_) })
    if ($unknown.Count -gt 0) { Stop-Installation "unknown harness $($unknown -join ', '); known: $($HarnessExecutables.Keys -join ', ')" 64 }
    return $requested
}

function Get-InstallDirectory {
    if ($Scope -eq "user") { return $HOME }
    if (-not $Project) { Stop-Installation "-Scope project needs -Project DIR" 64 }
    if (-not (Test-Path -LiteralPath $Project -PathType Container)) { Stop-Installation "the directory $Project does not exist" 66 }
    return (Resolve-Path -LiteralPath $Project).Path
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
    if (-not (Test-CanAsk)) { Stop-Installation "confirmation needed; pass -Yes" 77 }
    $answer = Read-Host "$Question [y/N]"
    return ($answer -eq "y" -or $answer -eq "Y")
}

function Get-Platform {
    $architecture = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
    $names = @{ "x64" = "amd64"; "arm64" = "arm64" }
    if (-not $names.ContainsKey($architecture)) { Stop-Installation "unsupported processor $architecture" 69 }
    return "windows-$($names[$architecture])"
}

function Resolve-Version {
    if ($Version) { return $Version.TrimStart("v") }
    $response = Invoke-WebRequest -Uri "https://github.com/$Repository/releases/latest" -MaximumRedirection 5 -UseBasicParsing
    $latest = $response.BaseResponse.ResponseUri.AbsoluteUri
    if (-not $latest) { $latest = $response.BaseResponse.RequestMessage.RequestUri.AbsoluteUri }
    $found = ($latest -split "/v")[-1]
    if ($found -notmatch '^\d+\.\d+\.\d+([.-][0-9A-Za-z.-]+)?$') { Stop-Installation "the latest release of $Repository could not be found" 69 }
    return $found
}

function Test-Checksum([string]$Directory, [string]$Asset) {
    $line = Get-Content -LiteralPath (Join-Path $Directory "SHA256SUMS") | Where-Object { ($_ -split '\s+\*?')[1] -eq $Asset } | Select-Object -First 1
    if (-not $line) { Stop-Installation "SHA256SUMS has no entry for $Asset" 65 }
    $expected = ($line -split '\s+')[0].ToLowerInvariant()
    $actual = (Get-FileHash -Algorithm SHA256 -LiteralPath (Join-Path $Directory $Asset)).Hash.ToLowerInvariant()
    if ($expected -ne $actual) { Stop-Installation "checksum mismatch for ${Asset}: expected $expected, got $actual" 65 }
    Write-Output "checksum verified: $actual"
}

function Get-ReleaseBinary([string]$Directory) {
    $resolved = Resolve-Version
    $asset = "asdd-$resolved-$(Get-Platform).exe"
    $base = "https://github.com/$Repository/releases/download/v$resolved"
    Write-Output "downloading $asset from $base"
    Invoke-WebRequest -Uri "$base/$asset" -OutFile (Join-Path $Directory $asset) -UseBasicParsing
    Invoke-WebRequest -Uri "$base/SHA256SUMS" -OutFile (Join-Path $Directory "SHA256SUMS") -UseBasicParsing
    Test-Checksum $Directory $asset
    Move-Item -LiteralPath (Join-Path $Directory $asset) -Destination (Join-Path $Directory "asdd.exe")
}

function Build-SourceBinary([string]$Directory) {
    if (-not (Test-Path -LiteralPath (Join-Path $FromSource "go.mod"))) { Stop-Installation "$FromSource is not the A-SDD source directory" 66 }
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) { Stop-Installation "go is required to build from source" 69 }
    Write-Output "building asdd from $FromSource"
    Push-Location -LiteralPath $FromSource
    try {
        $env:CGO_ENABLED = "0"
        & go build -trimpath -o (Join-Path $Directory "asdd.exe") ./runtime/cmd/asdd
        if ($LASTEXITCODE -ne 0) { Stop-Installation "the build failed" 70 }
    }
    finally { Pop-Location }
}

function Get-Binary([string]$Directory) {
    if ($FromSource) { Build-SourceBinary $Directory; return }
    Get-ReleaseBinary $Directory
}

function Install-Binary([string]$Directory) {
    $source = Join-Path $Directory "asdd.exe"
    $destination = Join-Path $BinDir "asdd.exe"
    $version = & $source --version
    if ($LASTEXITCODE -ne 0) { Stop-Installation "the binary does not run on this machine" 70 }
    Write-Host "binary: $destination ($version)"
    if ($DryRun) { return $source }
    if (-not (Confirm-Step "Write ${destination}?")) { Stop-Installation "stopped before writing the binary" 1 }
    New-Item -ItemType Directory -Force -Path $BinDir | Out-Null
    if (Test-Path -LiteralPath $destination) { Copy-Item -LiteralPath $destination -Destination "$destination.backup-$(Get-Date -Format yyyyMMddHHmmss)" }
    Copy-Item -LiteralPath $source -Destination $destination -Force
    & $destination validate | Out-Null
    if ($LASTEXITCODE -ne 0) { Stop-Installation "the installed binary does not validate its own plugin sources" 70 }
    Write-Host "installed and validated $destination"
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if (($userPath -split ";") -notcontains $BinDir) { Write-Host "add $BinDir to the user Path so that the harnesses can start asdd" }
    return $destination
}

function Get-Targets {
    $requested = @(Get-RequestedHarnesses)
    if ($requested.Count -gt 0) { return $requested }
    return @($HarnessExecutables.Keys | Where-Object { Get-Command $HarnessExecutables[$_] -ErrorAction SilentlyContinue })
}

function Install-Packages([string]$Binary, [string]$InstallDirectory) {
    $targets = @(Get-Targets)
    if ($targets.Count -eq 0) { Write-Output "no harness found; install one and run this again with -Harness"; return }
    Write-Output "harnesses: $($targets -join ' ')"
    foreach ($target in $targets) {
        Write-Output "== $target"
        & $Binary install --target $target --scope $Scope --dir $InstallDirectory --dry-run
        if ($DryRun) { continue }
        if (-not (Confirm-Step "Write the $target package into ${InstallDirectory}?")) { Write-Output "skipped $target"; continue }
        & $Binary install --target $target --scope $Scope --dir $InstallDirectory
    }
}

function Invoke-Main {
    Get-RequestedHarnesses | Out-Null
    $installDirectory = Get-InstallDirectory
    $work = Join-Path ([System.IO.Path]::GetTempPath()) ("asdd-install-" + [guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Path $work | Out-Null
    try {
        Get-Binary $work
        $binary = Install-Binary $work
        Install-Packages $binary $installDirectory
        Write-Output "done; run asdd doctor inside a project to check the installation"
    }
    finally { Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue }
}

Invoke-Main
