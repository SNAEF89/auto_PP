# Prepare 10 unique demo vehicles and 10 inspections.
# Run from the auto_PP project directory while Docker Compose is running.
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)
$inspectionUrl = 'http://127.0.0.1:8081'
$conclusionUrl = 'http://127.0.0.1:8082'
$target = 10

function Invoke-Compose {
    & docker compose @args
    if ($LASTEXITCODE -ne 0) { throw "Docker Compose command failed: $($args -join ' ')" }
}

function Assert-Check([bool]$Condition, [string]$Message) {
    if (-not $Condition) { throw $Message }
}

function Invoke-Sql([string]$Database, [string]$Sql) {
    Invoke-Compose exec -T postgres psql -X -U $dbUser -d $Database -v ON_ERROR_STOP=1 -At -c $Sql
}

function Get-Api([string]$Url) {
    $response = Invoke-RestMethod -Uri $Url -Method Get -TimeoutSec 10
    # PowerShell 5.1 can return a JSON array as one pipeline object. Unwrap it.
    if ($null -ne $response) { foreach ($entry in $response) { $entry } }
}

function Send-Api([string]$Url, [string]$Method, $Body) {
    if ($null -eq $Body) {
        Invoke-RestMethod -Uri $Url -Method $Method -TimeoutSec 20
    } else {
        $json = $Body | ConvertTo-Json -Compress
        Invoke-RestMethod -Uri $Url -Method $Method -ContentType 'application/json; charset=utf-8' -Body ([Text.Encoding]::UTF8.GetBytes($json)) -TimeoutSec 20
    }
}

# Normalize look-alike Latin and Cyrillic plate letters, spaces and case.
# Keep the earliest registered vehicle for each plate.
$plateExpression = "translate(upper(regexp_replace(btrim(plate_number), '[[:space:]]', '', 'g')), U&'\0410\0412\0415\041A\041C\041D\041E\0420\0421\0422\0423\0425', 'ABEKMHOPCTYX')"

function Test-QueueEmpty {
    $pending = [int](Invoke-Sql 'inspection_db' 'SELECT count(*) FROM inspection_outbox WHERE published_at IS NULL;')
    if ($pending -ne 0) { return $false }
    $lines = @(Invoke-Compose exec -T kafka /opt/kafka/bin/kafka-consumer-groups.sh --bootstrap-server kafka:19092 --describe --group $group)
    $found = $false
    foreach ($line in $lines) {
        $columns = $line.Trim() -split '\s+'
        if ($columns.Count -ge 6 -and $columns[0] -eq $group -and $columns[1] -eq $topic) {
            $found = $true
            if ($columns[5] -ne '0') { return $false }
        }
    }
    return $found
}

function New-Backup {
    $stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
    $directory = Join-Path $HOME ("auto_PP_demo_backup_" + $stamp)
    New-Item -ItemType Directory -Path $directory -ErrorAction Stop | Out-Null
    foreach ($database in @('inspection_db', 'conclusion_db')) {
        $remote = "/tmp/auto_pp_${stamp}_${database}.dump"
        $local = Join-Path $directory "$database.dump"
        Invoke-Compose exec -T postgres pg_dump -U $dbUser -Fc -f $remote $database | Out-Null
        Invoke-Compose cp "postgres:$remote" $local | Out-Null
        Assert-Check ((Test-Path -LiteralPath $local) -and (Get-Item -LiteralPath $local).Length -gt 0) "Backup missing: $local"
        Invoke-Compose exec -T postgres pg_restore --list $remote | Out-Null
        Invoke-Compose exec -T postgres rm $remote | Out-Null
    }
    Write-Host "Database backups: $directory"
}

# Existing test data is kept where possible; these are synthetic demo identifiers.
$catalog = @(
    @{brand='Kia';        model='Rio';        plate_number='C721PK59'; vin='Z94C241BBNR100001'; fault=''},
    @{brand='Hyundai';    model='Solaris';    plate_number='E382MX59'; vin='Z94K241CBNR100002'; fault='brakes_ok'},
    @{brand='Volkswagen'; model='Polo';       plate_number='M914TA59'; vin='XW8ZZZ61ZNG100003'; fault=''},
    @{brand='Renault';    model='Duster';     plate_number='K506CE59'; vin='X7LHSRDJGNK100004'; fault=''},
    @{brand='Skoda';      model='Rapid';      plate_number='P605YE59'; vin='XW8AC2NHXNK100005'; fault='tires_ok'},
    @{brand='Nissan';     model='Qashqai';    plate_number='T188KA59'; vin='SJNFAAJ11U3100006'; fault=''},
    @{brand='Ford';       model='Focus';      plate_number='H347CM59'; vin='X9FMXXEEBMN100007'; fault=''},
    @{brand='Mazda';      model='CX-5';       plate_number='Y829BK59'; vin='JMZKF6W7AN0100008'; fault=''},
    @{brand='Mitsubishi'; model='Outlander';  plate_number='B615HP59'; vin='JMBXTGF7WNZ100009'; fault='lights_ok'},
    @{brand='Honda';      model='CR-V';       plate_number='A943XT59'; vin='SHSRE6850NU100010'; fault=''}
)

foreach ($item in $catalog) {
    Assert-Check ($item.vin -cmatch '^[A-HJ-NPR-Z0-9]{17}$') "Invalid demo VIN: $($item.vin)"
}

$null = Get-Api "$inspectionUrl/health"
$null = Get-Api "$conclusionUrl/health"
$dbUser = ([string](Invoke-Compose exec -T postgres printenv POSTGRES_USER)).Trim()
$group = ([string](Invoke-Compose exec -T conclusion-service printenv KAFKA_GROUP_ID)).Trim()
$topic = ([string](Invoke-Compose exec -T conclusion-service printenv KAFKA_TOPIC)).Trim()
Assert-Check ($dbUser -and $group -and $topic) 'Cannot read PostgreSQL/Kafka environment.'

$uniqueCount = [int](Invoke-Sql 'inspection_db' "SELECT count(DISTINCT $plateExpression) FROM vehicles;")
Assert-Check ($uniqueCount -le $target) "More than 10 unique vehicles exist. No records have been deleted."
$initialVehicles = [int](Invoke-Sql 'inspection_db' 'SELECT count(*) FROM vehicles;')
$initialInspections = [int](Invoke-Sql 'inspection_db' 'SELECT count(*) FROM inspections;')
Write-Host "Before: $initialVehicles vehicles, $initialInspections inspections, $uniqueCount unique plates."
Write-Host 'Keep the earliest vehicle per plate and its latest completed inspection (or latest draft).'
Write-Host 'Remove duplicate vehicles, extra inspections and related conclusions.'
Write-Host 'Do not register or edit any records while this script runs.'
if ((Read-Host 'Type YES to continue') -cne 'YES') { Write-Host 'Cancelled.'; return }

$stopped = $false
try {
    $stopped = $true
    Invoke-Compose stop web | Out-Null
    # Drain events before deleting their referenced inspections. Do not reset Kafka offsets.
    $deadline = (Get-Date).AddSeconds(90)
    $drained = $false
    do {
        if (Test-QueueEmpty) { $drained = $true; break }
        Start-Sleep -Seconds 2
    } while ((Get-Date) -lt $deadline)
    Assert-Check $drained 'Kafka has pending/unconfirmed events. Cleanup cancelled.'
    Invoke-Compose stop inspection-service conclusion-service | Out-Null
    Assert-Check (Test-QueueEmpty) 'Kafka queue is not empty after stopping services. Cleanup cancelled.'
    $uniqueCount = [int](Invoke-Sql 'inspection_db' "SELECT count(DISTINCT $plateExpression) FROM vehicles;")
    Assert-Check ($uniqueCount -le $target) 'More than 10 unique vehicles exist after stopping services.'
    New-Backup

    $cleanupSql = @"
BEGIN;
CREATE TEMP TABLE keep_vehicles ON COMMIT DROP AS
SELECT min(id) AS id FROM vehicles GROUP BY $plateExpression;
CREATE TEMP TABLE keep_inspections ON COMMIT DROP AS
SELECT DISTINCT ON (i.vehicle_id) i.id
FROM inspections i JOIN keep_vehicles v ON v.id = i.vehicle_id
ORDER BY i.vehicle_id, (i.status = 'completed') DESC, i.created_at DESC, i.id DESC;
DELETE FROM inspection_outbox WHERE inspection_id NOT IN (SELECT id FROM keep_inspections);
DELETE FROM inspections WHERE id NOT IN (SELECT id FROM keep_inspections);
DELETE FROM vehicles WHERE id NOT IN (SELECT id FROM keep_vehicles);
COMMIT;
"@
    Invoke-Sql 'inspection_db' $cleanupSql | Out-Null
    # Databases are separate: remove only conclusions with no retained completed inspection.
    $retained = @(Invoke-Sql 'inspection_db' "SELECT id FROM inspections WHERE status = 'completed' ORDER BY id;")
    if ($retained.Count -gt 0) {
        foreach ($id in $retained) { Assert-Check ($id -match '^\d+$') 'Unexpected inspection ID.' }
        $ids = $retained -join ','
        Invoke-Sql 'conclusion_db' "DELETE FROM conclusions WHERE inspection_id NOT IN ($ids);" | Out-Null
    } else {
        Invoke-Sql 'conclusion_db' 'DELETE FROM conclusions;' | Out-Null
    }
    # Keep other Redis keys and do not reset PostgreSQL sequences.
    $keys = @(Invoke-Compose exec -T redis redis-cli --scan --pattern 'vehicle:*')
    foreach ($key in $keys) {
        if ($key -match '^vehicle:\d+$') { Invoke-Compose exec -T redis redis-cli DEL $key | Out-Null }
    }
    Write-Host 'Duplicate records and related cache entries removed.'
} finally {
    if ($stopped) {
        Invoke-Compose up -d --wait --wait-timeout 120 inspection-service conclusion-service web | Out-Null
    }
}

$vehicles = @(Get-Api "$inspectionUrl/vehicles")
$inspections = @(Get-Api "$inspectionUrl/inspections")
$knownVINs = @($vehicles | ForEach-Object { $_.vin })
# Plate normalization is also used to avoid choosing a new plate already in use.
$knownPlates = @(Invoke-Sql 'inspection_db' "SELECT $plateExpression FROM vehicles;")
$needed = $target - $vehicles.Count
$available = @($catalog | Where-Object { $_.vin -notin $knownVINs -and $_.plate_number -notin $knownPlates })
Assert-Check ($needed -ge 0 -and $available.Count -ge $needed) 'Not enough non-conflicting demo vehicles.'
$newVehicleIds = @()
for ($i = 0; $i -lt $needed; $i++) {
    $entry = $available[$i]
    $vehicle = Send-Api "$inspectionUrl/vehicles" 'POST' @{
        vin=$entry.vin; plate_number=$entry.plate_number; brand=$entry.brand; model=$entry.model
    }
    Assert-Check ([long]$vehicle.id -gt 0) 'Vehicle creation failed.'
    $newVehicleIds += [long]$vehicle.id
    $vehicles += $vehicle
    Write-Host "Added $($entry.brand) $($entry.model): $($entry.plate_number)"
}

# Register one inspection for any vehicle without one.
$missing = @($vehicles | Where-Object { $vehicleId = [long]$_.id; @($inspections | Where-Object { [long]$_.vehicle_id -eq $vehicleId }).Count -eq 0 })
$newCompleted = @()
for ($i = 0; $i -lt $missing.Count; $i++) {
    $vehicle = $missing[$i]
    $item = Send-Api "$inspectionUrl/inspections" 'POST' @{vehicle_id=[long]$vehicle.id}
    Assert-Check ([long]$item.id -gt 0 -and $item.status -eq 'draft') 'Inspection creation failed.'
    # Leave the last newly added inspection in draft for a live demo.
    if ($i -eq $missing.Count - 1 -and $newVehicleIds -contains [long]$vehicle.id) {
        Write-Host "Inspection $($item.id): draft"
        continue
    }
    $checks = @{brakes_ok=$true; steering_ok=$true; lights_ok=$true; tires_ok=$true; wipers_ok=$true}
    $sample = @($catalog | Where-Object { $_.vin -eq $vehicle.vin })
    if ($sample.Count -eq 1 -and $sample[0].fault) { $checks[$sample[0].fault] = $false }
    $null = Send-Api "$inspectionUrl/inspections/$($item.id)/checks" 'PUT' $checks
    $completed = Send-Api "$inspectionUrl/inspections/$($item.id)/complete" 'POST' $null
    Assert-Check ($completed.status -eq 'completed') 'Inspection completion failed.'
    $newCompleted += [long]$item.id
    Write-Host "Inspection $($item.id): completed"
}

# Old retained completed inspections may predate Kafka integration.
# Fill only missing OLD conclusions via the existing gRPC-backed manual endpoint.
$conclusions = @(Get-Api "$conclusionUrl/conclusions")
$completedInspections = @(Get-Api "$inspectionUrl/inspections" | Where-Object { $_.status -eq 'completed' })
foreach ($item in $completedInspections) {
    $id = [long]$item.id
    if ($id -notin $newCompleted -and $id -notin @($conclusions | ForEach-Object { [long]$_.inspection_id })) {
        $null = Send-Api "$conclusionUrl/conclusions/generate" 'POST' @{inspection_id=$id}
    }
}
# New conclusions must be produced automatically through Kafka and gRPC.
$deadline = (Get-Date).AddSeconds(90)
do {
    $conclusions = @(Get-Api "$conclusionUrl/conclusions")
    $conclusionIds = @($conclusions | ForEach-Object { [long]$_.inspection_id })
    $waiting = @($completedInspections | Where-Object { [long]$_.id -notin $conclusionIds })
    if ($waiting.Count -eq 0) { break }
    Start-Sleep -Seconds 2
} while ((Get-Date) -lt $deadline)
Assert-Check ($waiting.Count -eq 0) 'Some completed inspections have no conclusion. Check service logs.'

$vehicles = @(Get-Api "$inspectionUrl/vehicles")
$inspections = @(Get-Api "$inspectionUrl/inspections")
$uniquePlates = [int](Invoke-Sql 'inspection_db' "SELECT count(DISTINCT $plateExpression) FROM vehicles;")
Assert-Check ($vehicles.Count -eq $target -and $uniquePlates -eq $target) 'Vehicle count or plate uniqueness check failed.'
Assert-Check ($inspections.Count -eq $target) 'Inspection count check failed.'
Assert-Check (@($vehicles | ForEach-Object { $_.vin } | Sort-Object -Unique).Count -eq $target) 'VIN uniqueness check failed.'
foreach ($vehicle in $vehicles) {
    $id = [long]$vehicle.id
    Assert-Check (@($inspections | Where-Object { [long]$_.vehicle_id -eq $id }).Count -eq 1) "Vehicle $id does not have exactly one inspection."
}
foreach ($item in $inspections) {
    $id = [long]$item.id
    $result = @($conclusions | Where-Object { [long]$_.inspection_id -eq $id })
    if ($item.status -eq 'completed') {
        Assert-Check ($result.Count -eq 1) "Inspection $id has no unique conclusion."
        $passed = $item.brakes_ok -and $item.steering_ok -and $item.lights_ok -and $item.tires_ok -and $item.wipers_ok
        Assert-Check ($result[0].passed -eq $passed) "Incorrect conclusion for inspection $id."
    } else {
        Assert-Check ($result.Count -eq 0) "Draft $id has a conclusion."
    }
}
Assert-Check ($conclusions.Count -eq $completedInspections.Count) 'Unexpected extra conclusions.'
Write-Host ''
$vehicles | Sort-Object {[long]$_.id} | Format-Table id, brand, model, plate_number, vin
Write-Host "Vehicles: $($vehicles.Count)"
Write-Host "Inspections: $($inspections.Count)"
Write-Host "Drafts: $(@($inspections | Where-Object {$_.status -eq 'draft'}).Count)"
Write-Host "Passed: $(@($conclusions | Where-Object {$_.passed -eq $true}).Count)"
Write-Host "Failed: $(@($conclusions | Where-Object {$_.passed -eq $false}).Count)"
Write-Host 'Demo data prepared successfully. Refresh the browser at http://localhost:8080.'
