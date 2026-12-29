$ErrorActionPreference = "Stop"

$collectorUninstaller = Join-Path $PSScriptRoot "uninstall-collector.ps1"
& $collectorUninstaller

$installDir = Join-Path $env:LOCALAPPDATA "Programs\ProcMosaic"
$targetBinary = Join-Path $installDir "procmosaic.exe"
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (-not [string]::IsNullOrWhiteSpace($userPath)) {
    $pathEntries = @($userPath -split ";" | Where-Object {
        -not [string]::IsNullOrWhiteSpace($_) -and $_.TrimEnd("\") -ine $installDir.TrimEnd("\")
    })
    [Environment]::SetEnvironmentVariable("Path", ($pathEntries -join ";"), "User")
}

if (Test-Path -LiteralPath $targetBinary) {
    Remove-Item -LiteralPath $targetBinary -Force
}
if (Test-Path -LiteralPath $installDir) {
    Remove-Item -LiteralPath $installDir -Force -ErrorAction SilentlyContinue
}
Write-Host "ProcMosaic CLI removed."
