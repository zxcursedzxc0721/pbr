#requires -Version 5.1
[CmdletBinding()]
param(
    [switch]$SkipTests
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

if (-not (Test-Path (Join-Path $root 'assets\ProxyBridgeCore.dll'))) {
    throw 'assets\ProxyBridgeCore.dll not found: engine binaries must be present in the assets folder.'
}

$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'

if (-not $SkipTests) {
    Write-Host 'Running go test ./...'
    go test ./...
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    Write-Host 'Running go vet'
    # cstr() in internal/engine intentionally converts a C callback uintptr to a
    # pointer; the unsafeptr checker cannot know that. All other checks are on.
    go vet -unsafeptr=false ./...
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

New-Item -ItemType Directory -Force -Path (Join-Path $root 'dist') | Out-Null

Write-Host 'Building dist\pbr.exe'
go build -trimpath -ldflags '-s -w' -o (Join-Path $root 'dist\pbr.exe') .
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

& (Join-Path $root 'dist\pbr.exe') version
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$size = [math]::Round((Get-Item (Join-Path $root 'dist\pbr.exe')).Length / 1MB, 2)
Write-Host "Done: $root\dist\pbr.exe ($size MB)"
