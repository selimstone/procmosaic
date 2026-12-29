param(
    [switch]$Elevated
)

$ErrorActionPreference = "Stop"

$serviceName = "ProcMosaicCollector"
$serviceDisplayName = "ProcMosaic Collector"
$installDir = Join-Path $env:ProgramFiles "ProcMosaic"
$targetBinary = Join-Path $installDir "procmosaic-collector.exe"

$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = New-Object Security.Principal.WindowsPrincipal($identity)
$isAdministrator = $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)

if (-not $isAdministrator) {
    $hostPath = (Get-Process -Id $PID).Path
    $arguments = @(
        "-NoProfile",
        "-ExecutionPolicy", "Bypass",
        "-File", "`"$PSCommandPath`"",
        "-Elevated"
    )
    $process = Start-Process -FilePath $hostPath -Verb RunAs -Wait -PassThru -ArgumentList $arguments
    if ($process.ExitCode -ne 0) {
        throw "Collector service installation failed with exit code $($process.ExitCode)."
    }
    return
}

$repoRoot = Split-Path -Parent $PSScriptRoot
$tempBinary = Join-Path $env:TEMP "procmosaic-collector-$PID.tmp.exe"
try {
    Push-Location $repoRoot
    try {
        & go build -trimpath -o $tempBinary ./cmd/procmosaic-collector
        if ($LASTEXITCODE -ne 0) {
            throw "Collector build failed with exit code $LASTEXITCODE."
        }
    }
    finally {
        Pop-Location
    }

    New-Item -ItemType Directory -Force -Path $installDir | Out-Null
    Move-Item -LiteralPath $tempBinary -Destination $targetBinary -Force

    $service = Get-Service -Name $serviceName -ErrorAction SilentlyContinue
    if ($null -ne $service) {
        if ($service.Status -ne "Stopped") {
            Stop-Service -Name $serviceName -Force
            (Get-Service -Name $serviceName).WaitForStatus("Stopped", [TimeSpan]::FromSeconds(30))
        }
        & sc.exe config $serviceName "binPath=" "`"$targetBinary`"" "start=" "auto" "obj=" "LocalSystem" "DisplayName=" "`"$serviceDisplayName`""
        if ($LASTEXITCODE -ne 0) {
            throw "Could not update the $serviceName service (sc.exe exit code $LASTEXITCODE)."
        }
    }
    else {
        & sc.exe create $serviceName "binPath=" "`"$targetBinary`"" "start=" "auto" "obj=" "LocalSystem" "DisplayName=" "`"$serviceDisplayName`""
        if ($LASTEXITCODE -ne 0) {
            throw "Could not create the $serviceName service (sc.exe exit code $LASTEXITCODE)."
        }
    }

    & sc.exe failure $serviceName "reset=" "86400" "actions=" "restart/5000/restart/5000/restart/5000"
    if ($LASTEXITCODE -ne 0) {
        throw "Could not configure service recovery (sc.exe exit code $LASTEXITCODE)."
    }
    Start-Service -Name $serviceName
    (Get-Service -Name $serviceName).WaitForStatus("Running", [TimeSpan]::FromSeconds(30))
    Write-Host "ProcMosaic Collector service installed and running."
}
finally {
    if (Test-Path -LiteralPath $tempBinary) {
        Remove-Item -LiteralPath $tempBinary -Force
    }
}
