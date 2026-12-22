param([int]$Port = 8080)
$ErrorActionPreference = "Stop"
$base = "http://127.0.0.1:$Port"

function Assert-Check([bool]$Condition, [string]$Message) {
    if (-not $Condition) { throw $Message }
    Write-Host "OK: $Message"
}

$page = Invoke-WebRequest -UseBasicParsing "$base/" -TimeoutSec 10
Assert-Check ($page.StatusCode -eq 200 -and $page.Content -match 'id="modal"' -and $page.Content -match '/app.js') "Web HTML"
Assert-Check ($page.Content -notmatch 'class="eyebrow"') "No operator heading"
foreach ($path in @("styles.css", "app.js")) {
    $asset = Invoke-WebRequest -UseBasicParsing "$base/$path" -TimeoutSec 10
    Assert-Check ($asset.StatusCode -eq 200 -and $asset.RawContentLength -gt 100) "Static asset: $path"
}
foreach ($svc in @("inspection", "conclusion")) {
    $health = Invoke-RestMethod "$base/api/$svc/health" -TimeoutSec 10
    Assert-Check ($health.status -eq "ok" -and $health.service -eq $svc) "Proxy health: $svc"
}
foreach ($path in @("inspection/vehicles", "inspection/inspections", "conclusion/conclusions")) {
    $reply = Invoke-WebRequest -UseBasicParsing "$base/api/$path" -TimeoutSec 10
    Assert-Check ($reply.StatusCode -eq 200) "Proxy list: $path"
    $null = ConvertFrom-Json -InputObject $reply.Content
}
Write-Host "All web checks passed"
