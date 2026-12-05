#!/usr/bin/env pwsh
# XCli installer for Windows (PowerShell).
# Run from PowerShell:  powershell -ExecutionPolicy Bypass -File install.ps1
# Run from CMD:         powershell -ExecutionPolicy Bypass -File install.ps1

$ErrorActionPreference = 'Stop'

$App = 'xcli'
$Repo = 'getxeyronoxz/XCli'
$InstallDir = Join-Path $env:LOCALAPPDATA "Programs\$App"

function Write-Info($message) { Write-Host "${App}: $message" -ForegroundColor Cyan }
function Write-Warn($message) { Write-Host "${App}: $message" -ForegroundColor Yellow }
function Write-Err($message) { Write-Host "${App}: $message" -ForegroundColor Red }

$arch = if ([System.Environment]::Is64BitOperatingSystem) { 'x86_64' } else { 'i386' }
$requestedVersion = $env:VERSION

if ($requestedVersion) {
    $tag = "v$($requestedVersion.TrimStart('v'))"
    $url = "https://github.com/$Repo/releases/download/$tag/$App-windows-$arch.zip"
} else {
    $url = "https://github.com/$Repo/releases/latest/download/$App-windows-$arch.zip"
}

$tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("xcli-install-" + [System.Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmpDir | Out-Null

try {
    Write-Info "Downloading $url"
    $zipPath = Join-Path $tmpDir "$App.zip"
    Invoke-WebRequest -Uri $url -OutFile $zipPath -UseBasicParsing

    Expand-Archive -Path $zipPath -DestinationPath $tmpDir -Force

    $binary = Get-ChildItem -Path $tmpDir -Filter "$App.exe" -Recurse | Select-Object -First 1
    if (-not $binary) {
        throw "xcli.exe not found in the downloaded archive"
    }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    Copy-Item -Path $binary.FullName -Destination (Join-Path $InstallDir "$App.exe") -Force

    # Add to the user PATH when it is not there yet
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (-not $userPath) {
        $userPath = ''
    }
    if ($userPath -notlike "*$InstallDir*") {
        [Environment]::SetEnvironmentVariable('Path', ($userPath.TrimEnd(';') + ';' + $InstallDir), 'User')
        Write-Info "Added $InstallDir to your user PATH (restart the terminal to pick it up)"
    }

    # SetEnvironmentVariable only affects new terminals, so also refresh this
    # session's PATH: after the one-liner form `xcli` must work right away.
    if ($env:Path -notlike "*$InstallDir*") {
        $env:Path = "$env:Path;$InstallDir"
    }

    Write-Info "Installed $App to $InstallDir"
    Write-Info "Run '$App -v' to check the installation"
} catch {
    Write-Err "Installation failed: $($_.Exception.Message)"
    # throw, not exit: under `irm | iex` an `exit` would close the user's
    # PowerShell window; under -File the process still exits non-zero.
    throw
} finally {
    Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
