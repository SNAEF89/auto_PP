$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$Bin = go env GOBIN
if ($LASTEXITCODE -ne 0) { throw "go env failed" }
if (-not $Bin) { $Bin = Join-Path (go env GOPATH) "bin" }
$env:Path += ";$Bin"

foreach ($Tool in @("protoc", "protoc-gen-go", "protoc-gen-go-grpc", "protoc-gen-grpc-gateway", "protoc-gen-openapiv2")) {
    if (-not (Get-Command $Tool -ErrorAction SilentlyContinue)) {
        throw "Missing tool: $Tool"
    }
}

function Invoke-Protoc {
    & protoc @args
    if ($LASTEXITCODE -ne 0) { throw "protoc failed: $LASTEXITCODE" }
}

function Generate-Go([string]$Service, [string]$Schema) {
    $Module = "auto_PP/$Service-service"
    $Target = "${Service}-service/internal/pb/${Schema}pb"
    $Mapping = "M${Schema}.proto=$Module/internal/pb/${Schema}pb"
    New-Item -ItemType Directory -Force $Target | Out-Null
    Invoke-Protoc -I api "--go_out=$Target" --go_opt=paths=source_relative "--go_opt=$Mapping" `
        "--go-grpc_out=$Target" --go-grpc_opt=paths=source_relative "--go-grpc_opt=$Mapping" "api/${Schema}.proto"
}

function Generate-Gateway([string]$Service) {
    $Module = "auto_PP/$Service-service"
    $Target = "${Service}-service/internal/pb/${Service}pb"
    $Mapping = "M${Service}.proto=$Module/internal/pb/${Service}pb"
    $Rules = "api/${Service}-http.yaml"
    Invoke-Protoc -I api "--grpc-gateway_out=$Target" --grpc-gateway_opt=paths=source_relative `
        "--grpc-gateway_opt=$Mapping" "--grpc-gateway_opt=grpc_api_configuration=$Rules" `
        "api/${Service}.proto"
    Invoke-Protoc -I api "--openapiv2_out=${Service}-service/docs" `
        "--openapiv2_opt=grpc_api_configuration=$Rules" --openapiv2_opt=json_names_for_fields=false `
        "api/${Service}.proto"
}

Push-Location $Root
try {
    Generate-Go inspection inspection
    Generate-Go conclusion inspection
    Generate-Go conclusion conclusion
    Generate-Gateway inspection
    Generate-Gateway conclusion
    Write-Host "Protobuf, gRPC-Gateway and Swagger files generated"
} finally {
    Pop-Location
}
