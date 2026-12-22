param(
    [string]$ReportDir = (Join-Path $env:TEMP "auto_PP_coverage"),
    [switch]$Detailed
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
New-Item -ItemType Directory -Force $ReportDir | Out-Null
$ReportDir = (Resolve-Path -LiteralPath $ReportDir).Path
$PreviousGoWork = $env:GOWORK
$fullProfiles = @()
$handwrittenProfiles = @()

function Write-CoverageTotal([string]$Label, [string[]]$Profiles) {
    [long]$Total = 0
    [long]$Covered = 0
    foreach ($profile in $Profiles) {
        foreach ($line in (Get-Content -LiteralPath $profile)) {
            if ($line -match '\s+(\d+)\s+(\d+)\s*$') {
                $statements = [long]$Matches[1]
                $count = [long]$Matches[2]
                $Total += $statements
                if ($count -gt 0) { $Covered += $statements }
            }
        }
    }
    if ($Total -eq 0) { throw "No statements in $Label profiles" }
    Write-Host ("{0}: {1:N1}% ({2}/{3} statements)" -f $Label, (100.0 * $Covered / $Total), $Covered, $Total)
}

try {
    $env:GOWORK = "off"
    foreach ($service in @("inspection", "conclusion")) {
        $module = Join-Path $Root "$service-service"
        $full = Join-Path $ReportDir "$service-full.out"
        $handwritten = Join-Path $ReportDir "$service-handwritten.out"
        Write-Host "=== $service-service ==="
        & go -C $module test ./... -count=1 "-coverpkg=./..." "-coverprofile=$full"
        if ($LASTEXITCODE -ne 0) { throw "Tests failed in $service-service" }

        Get-Content -LiteralPath $full |
            Where-Object { $_ -notmatch '[/\\]internal[/\\]pb[/\\]' } |
            Set-Content -LiteralPath $handwritten -Encoding ASCII

        Write-CoverageTotal "Generated code included" @($full)
        Write-CoverageTotal "Handwritten code only (excludes internal/pb)" @($handwritten)
        $fullProfiles += $full
        $handwrittenProfiles += $handwritten

        if ($Detailed) {
            & go -C $module tool cover "-func=$handwritten"
            if ($LASTEXITCODE -ne 0) { throw "Coverage tool failed for $service-service" }
        }
        $html = Join-Path $ReportDir "$service-handwritten.html"
        & go -C $module tool cover "-html=$handwritten" "-o=$html"
        if ($LASTEXITCODE -ne 0) { throw "Coverage HTML failed for $service-service" }
    }
    Write-Host "=== Both services ==="
    Write-CoverageTotal "Generated code included" $fullProfiles
    Write-CoverageTotal "Handwritten code only (excludes internal/pb)" $handwrittenProfiles
    Write-Host "Reports: $ReportDir"
} finally {
    $env:GOWORK = $PreviousGoWork
}
