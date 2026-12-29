$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
$installDir = Join-Path $env:LOCALAPPDATA "Programs\ProcMosaic"
$targetBinary = Join-Path $installDir "procmosaic.exe"
$tempBinary = Join-Path $installDir "procmosaic-$PID.tmp.exe"

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw "Go 1.26 or later is required. Install Go and run this script again."
}

New-Item -ItemType Directory -Force -Path $installDir | Out-Null

Push-Location $repoRoot
try {
    & go build -trimpath -o $tempBinary ./cmd/procmosaic
    if ($LASTEXITCODE -ne 0) {
        throw "ProcMosaic build failed with exit code $LASTEXITCODE."
    }
}
finally {
    Pop-Location
}

Move-Item -LiteralPath $tempBinary -Destination $targetBinary -Force

$collectorInstaller = Join-Path $PSScriptRoot "install-collector.ps1"
& $collectorInstaller

$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
$pathEntries = @()
if (-not [string]::IsNullOrWhiteSpace($userPath)) {
    $pathEntries = @($userPath -split ";" | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
}

$alreadyConfigured = $false
foreach ($entry in $pathEntries) {
    if ($entry.TrimEnd("\") -ieq $installDir.TrimEnd("\")) {
        $alreadyConfigured = $true
        break
    }
}

if (-not $alreadyConfigured) {
    $pathEntries += $installDir
    [Environment]::SetEnvironmentVariable("Path", ($pathEntries -join ";"), "User")
}

$currentEntries = @($env:Path -split ";" | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
if (-not ($currentEntries | Where-Object { $_.TrimEnd("\") -ieq $installDir.TrimEnd("\") })) {
    $env:Path = "$installDir;$env:Path"
}

Write-Host "ProcMosaic installed to: $targetBinary"
Write-Host "The current PowerShell session PATH has been updated."
Write-Host "The user PATH has been updated for future sessions."
Write-Host "Run: procmosaic --help"
