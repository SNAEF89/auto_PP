param(
    [string]$ReportDir = (Join-Path $env:TEMP "auto_PP_coverage"),
    [switch]$Detailed,
    [switch]$UnitOnly
)

$ErrorActionPreference = "Stop"
if ($UnitOnly -and -not $PSBoundParameters.ContainsKey("ReportDir")) {
    $ReportDir = Join-Path $env:TEMP "auto_PP_coverage_unit"
}
$testFilters = @()
if ($UnitOnly) {
    # Exclude component tests which start real HTTP/gRPC listeners.
    $testFilters += "-skip=^(TestGatewayHealth|TestApplicationLifecycle)$"
    Write-Host "Unit-focused coverage (network lifecycle tests excluded)"
} else {
    Write-Host "Coverage of all automated Go tests"
}
$Root = Split-Path -Parent $PSScriptRoot
New-Item -ItemType Directory -Force $ReportDir | Out-Null
$ReportDir = (Resolve-Path -LiteralPath $ReportDir).Path
$PreviousGoWork = $env:GOWORK
$fullProfiles = @()
$handwrittenProfiles = @()

function Write-CoverageTotal([string]$Label, [string[]]$Profiles) {
    # go test -coverpkg may emit the same source block more than once.
    # A statement is covered if at least one test execution reached its block.
    $blocks = @{}
    foreach ($profile in $Profiles) {
        foreach ($line in (Get-Content -LiteralPath $profile)) {
            if ($line -match '^(?<block>.+:\d+\.\d+,\d+\.\d+)\s+(?<statements>\d+)\s+(?<count>\d+)\s*$') {
                $key = $Matches["block"]
                $statements = [long]$Matches["statements"]
                $covered = [long]$Matches["count"] -gt 0
                if ($blocks.ContainsKey($key)) {
                    if ($blocks[$key].Statements -ne $statements) {
                        throw "Inconsistent coverage block: $key"
                    }
                    $blocks[$key].Covered = $blocks[$key].Covered -or $covered
                } else {
                    $blocks[$key] = @{ Statements = $statements; Covered = $covered }
                }
            } elseif ($line -notmatch '^mode: (set|count|atomic)$' -and $line.Trim() -ne "") {
                throw "Invalid coverage profile line: $line"
            }
        }
    }
    [long]$Total = 0
    [long]$Covered = 0
    foreach ($block in $blocks.Values) {
        $Total += $block.Statements
        if ($block.Covered) { $Covered += $block.Statements }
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
        & go -C $module test ./... -count=1 "-coverpkg=./..." "-coverprofile=$full" @testFilters
        if ($LASTEXITCODE -ne 0) { throw "Tests failed in $service-service" }

        Get-Content -LiteralPath $full |
            Where-Object { $_ -notmatch '[/\\]internal[/\\]pb[/\\]' } |
            Set-Content -LiteralPath $handwritten -Encoding ASCII

        Write-CoverageTotal "Generated code included" @($full)
        Write-CoverageTotal "Handwritten code only (excludes internal/pb)" @($handwritten)
        $fullProfiles += $full
        $handwrittenProfiles += $handwritten

        foreach ($profile in @($full, $handwritten)) {
            $result = & go -C $module tool cover "-func=$profile"
            if ($LASTEXITCODE -ne 0) { throw "Coverage tool failed for $service-service" }
            Write-Host "Go tool cover: $(Split-Path -Leaf $profile)"
            if ($Detailed -and $profile -eq $handwritten) {
                $result | Write-Host
            } else {
                $result | Select-String '^total:' | Write-Host
            }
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
