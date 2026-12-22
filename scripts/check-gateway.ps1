$ErrorActionPreference = "Stop"
$Inspection = "http://localhost:8081"
$Conclusion = "http://localhost:8082"

function Assert-Check([bool]$Condition, [string]$Message) {
    if (-not $Condition) { throw $Message }
    Write-Host "OK: $Message"
}

$health = Invoke-RestMethod "$Inspection/health"
Assert-Check ($health.status -eq "ok" -and $health.service -eq "inspection") "Inspection health"
$health = Invoke-RestMethod "$Conclusion/health"
Assert-Check ($health.status -eq "ok" -and $health.service -eq "conclusion") "Conclusion health"

$spec = Invoke-RestMethod "$Inspection/swagger/openapi.json"
Assert-Check ($spec.swagger -eq "2.0" -and $null -ne $spec.paths.'/inspections/{inspection_id}/checks'.put) "Generated inspection OpenAPI"
$spec = Invoke-RestMethod "$Conclusion/swagger/openapi.json"
Assert-Check ($spec.swagger -eq "2.0" -and $null -ne $spec.paths.'/conclusions/generate'.post) "Generated conclusion OpenAPI"

# Create test data using a random valid VIN.
$vin = "XTA219010N0" + [Guid]::NewGuid().ToString("N").Substring(0, 6).ToUpperInvariant()
$body = @{
    vin = $vin
    plate_number = "A123BC59"
    brand = "Lada"
    model = "Granta"
} | ConvertTo-Json
$vehicle = Invoke-RestMethod "$Inspection/vehicles" -Method Post -ContentType "application/json" -Body $body
Assert-Check ([long]$vehicle.id -gt 0) "Create vehicle"
$vehicleResult = Invoke-RestMethod "$Inspection/vehicles/$($vehicle.id)"
Assert-Check ($vehicleResult.vin -eq $vin) "Read vehicle"
$list = Invoke-RestMethod "$Inspection/vehicles"
Assert-Check (@($list | Where-Object { $_.vin -eq $vin }).Count -eq 1) "List vehicles"

$body = @{ vehicle_id = [long]$vehicle.id } | ConvertTo-Json
$item = Invoke-RestMethod "$Inspection/inspections" -Method Post -ContentType "application/json" -Body $body
$id = $item.id
Assert-Check ([long]$id -gt 0 -and $item.status -eq "draft") "Create inspection"
$rejected = $false
try {
    Invoke-RestMethod "$Inspection/inspections/$id/complete" -Method Post | Out-Null
} catch {
    if ($_.Exception.Response -and [int]$_.Exception.Response.StatusCode -eq 400) { $rejected = $true }
    else { throw }
}
Assert-Check $rejected "Reject incomplete inspection"

$body = @{
    brakes_ok = $true
    steering_ok = $true
    lights_ok = $false
    tires_ok = $true
    wipers_ok = $true
} | ConvertTo-Json
$item = Invoke-RestMethod "$Inspection/inspections/$id/checks" -Method Put -ContentType "application/json" -Body $body
Assert-Check ($null -ne $item.PSObject.Properties['lights_ok'] -and $item.lights_ok -eq $false) "Preserve false check value"
$item = Invoke-RestMethod "$Inspection/inspections/$id/complete" -Method Post
Assert-Check ($item.status -eq "completed" -and $item.completed_at) "Complete inspection"
$item = Invoke-RestMethod "$Inspection/inspections/$id"
Assert-Check ($item.status -eq "completed" -and $item.lights_ok -eq $false) "Read inspection"
$list = Invoke-RestMethod "$Inspection/inspections"
Assert-Check (@($list | Where-Object { [long]$_.id -eq [long]$id }).Count -eq 1) "List inspections"

# Wait for automatic Kafka processing; do not call Generate before checking it.
$deadline = (Get-Date).AddSeconds(30)
$result = $null
while ((Get-Date) -lt $deadline) {
    try {
        $result = Invoke-RestMethod "$Conclusion/conclusions/$id" -TimeoutSec 5
        break
    } catch {
        if (-not $_.Exception.Response -or [int]$_.Exception.Response.StatusCode -ne 404) { throw }
        Start-Sleep -Seconds 1
    }
}
Assert-Check ($null -ne $result -and [long]$result.inspection_id -eq [long]$id -and $null -ne $result.PSObject.Properties['passed'] -and $result.passed -eq $false) "Kafka + gRPC generated failed conclusion"
Assert-Check ($result.comment -eq "Техосмотр не пройден. Не пройдены проверки: осветительные приборы.") "Russian conclusion UTF-8"
$http = Invoke-WebRequest -UseBasicParsing "$Conclusion/conclusions/$id"
Assert-Check ([string]$http.Headers["Content-Type"] -match "charset=utf-8") "JSON charset"
$list = Invoke-RestMethod "$Conclusion/conclusions"
Assert-Check (@($list | Where-Object { [long]$_.inspection_id -eq [long]$id }).Count -eq 1) "List conclusions"
$body = @{ inspection_id = [long]$id } | ConvertTo-Json
$again = Invoke-RestMethod "$Conclusion/conclusions/generate" -Method Post -ContentType "application/json" -Body $body
Assert-Check ([long]$again.id -eq [long]$result.id) "Manual generation is idempotent"
$result
Write-Host "All Gateway checks passed"
