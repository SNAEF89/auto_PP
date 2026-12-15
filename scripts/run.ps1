param(
    [ValidateSet("inspection", "conclusion")]
    [string]$Service = "inspection"
)

Set-Location "$PSScriptRoot\.."

Get-Content .env | ForEach-Object {
    if ($_ -match '^([^#=]+)=(.*)$') {
        [Environment]::SetEnvironmentVariable(
            $matches[1].Trim(),
            $matches[2].Trim(),
            "Process"
        )
    }
}

$env:POSTGRES_HOST = "127.0.0.1"

go run "./cmd/$Service"