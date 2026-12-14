# A-SDD hook entry for PowerShell.
#
# It finds the asdd binary and forwards the hook call of a harness to it: the arguments
# as they came and the payload on the standard input. It decides nothing. The runtime
# (asdd hook dispatch) reads the payload and answers in the protocol of the harness.
#
# The binary is looked up in this order: the ASDD_BIN variable, the bin directory of the
# plugin, the PATH. When it is missing, the script prints a message for the harness on the
# standard error and ends with exit code 1. No harness reads 1 as "allow".
$ErrorActionPreference = 'Stop'

$BinaryName = 'asdd'
$MissingBinaryExitCode = 1

function Get-PluginBinDirectory {
    $pluginRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
    return (Join-Path $pluginRoot 'bin')
}

function Find-Binary {
    if ($env:ASDD_BIN -and (Test-Path -LiteralPath $env:ASDD_BIN -PathType Leaf)) {
        return $env:ASDD_BIN
    }
    foreach ($fileName in @("$BinaryName.exe", $BinaryName)) {
        $candidate = Join-Path (Get-PluginBinDirectory) $fileName
        if (Test-Path -LiteralPath $candidate -PathType Leaf) {
            return $candidate
        }
    }
    $onPath = Get-Command -Name $BinaryName -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($onPath) {
        return $onPath.Source
    }
    return $null
}

function Write-MissingBinary {
    [Console]::Error.WriteLine("A-SDD: the $BinaryName binary was not found, so this hook did not run and nothing was judged.")
    [Console]::Error.WriteLine("A-SDD: set ASDD_BIN, place the binary in $(Get-PluginBinDirectory), or put $BinaryName on the PATH.")
}

function Invoke-Main {
    param([string[]] $ForwardedArguments)

    $binary = Find-Binary
    if (-not $binary) {
        Write-MissingBinary
        exit $MissingBinaryExitCode
    }
    $payload = [Console]::In.ReadToEnd()
    $payload | & $binary hook dispatch @ForwardedArguments
    exit $LASTEXITCODE
}

Invoke-Main -ForwardedArguments $args
