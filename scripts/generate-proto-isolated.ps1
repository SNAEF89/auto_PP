# Run from any directory after installing protoc and its two Go plugins.
# The only source schema remains api/inspection.proto in the repository root.
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Push-Location $Root
try {
    foreach ($Service in @("inspection", "conclusion")) {
        $Module = "auto_PP/$Service-service"
        $Target = "$Service-service"
        $Mapping = "Mapi/inspection.proto=$Module/internal/pb/inspectionpb;inspectionpb"
        protoc --go_out=$Target --go_opt="module=$Module" --go_opt=$Mapping `
            --go-grpc_out=$Target --go-grpc_opt="module=$Module" --go-grpc_opt=$Mapping `
            api/inspection.proto
        if ($LASTEXITCODE -ne 0) {
            throw "protoc failed for $Service : $LASTEXITCODE"
        }
    }
} finally {
    Pop-Location
}
