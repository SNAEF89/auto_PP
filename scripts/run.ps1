param(
    [ValidateSet("inspection", "conclusion")]
    [string]$Service = "inspection"
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$EnvFile = Join-Path $Root ".env"
if (-not (Test-Path -LiteralPath $EnvFile -PathType Leaf)) {
    throw "Missing .env in project root"
}

Get-Content -LiteralPath $EnvFile | ForEach-Object {
    if ($_ -match '^([^#=]+)=(.*)$') {
        [Environment]::SetEnvironmentVariable(
            $matches[1].Trim(),
            $matches[2].Trim(),
            "Process"
        )
    }
}

$env:POSTGRES_HOST = "127.0.0.1"
$Module = Join-Path $Root "$Service-service"
$PreviousGoWork = $env:GOWORK
Push-Location $Module
try {
    $env:GOWORK = "off"
    go run "./cmd/$Service"
    if ($LASTEXITCODE -ne 0) {
        throw "go run failed: $LASTEXITCODE"
    }
} finally {
    $env:GOWORK = $PreviousGoWork
    Pop-Location
}
