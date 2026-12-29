param(
    [switch]$Elevated
)

$ErrorActionPreference = "Stop"

$serviceName = "ProcMosaicCollector"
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
        throw "Collector service removal failed with exit code $($process.ExitCode)."
    }
    return
}

$service = Get-Service -Name $serviceName -ErrorAction SilentlyContinue
if ($null -ne $service) {
    if ($service.Status -ne "Stopped") {
        Stop-Service -Name $serviceName -Force
        (Get-Service -Name $serviceName).WaitForStatus("Stopped", [TimeSpan]::FromSeconds(30))
    }
    & sc.exe delete $serviceName
    if ($LASTEXITCODE -ne 0) {
        throw "Could not remove the $serviceName service (sc.exe exit code $LASTEXITCODE)."
    }
}

if (Test-Path -LiteralPath $targetBinary) {
    Remove-Item -LiteralPath $targetBinary -Force
}
if (Test-Path -LiteralPath $installDir) {
    Remove-Item -LiteralPath $installDir -Force -ErrorAction SilentlyContinue
}
Write-Host "ProcMosaic Collector service removed."
