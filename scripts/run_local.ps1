# ./scripts/run-local.ps1
$ErrorActionPreference = "Stop"

Write-Host "Starting IP Tracker Service..." -ForegroundColor Green

# Read port from YAML config (internal/config/config.yaml)
$configPath = Join-Path $PSScriptRoot "..\internal\config\config.yaml"
if (-not (Test-Path $configPath)) {
    Write-Host "Warning: config.yaml not found at $configPath" -ForegroundColor Yellow
}

function Get-PortFromYaml {
    param(
        [string]$Path,
        [int]$Default = 8080
    )
    if (-not (Test-Path $Path)) { return $Default }
    $raw = Get-Content -Raw -Path $Path
    # Capture server.port inside server block first
    $match = [regex]::Match($raw, '(?ms)server:\s*(?:\r?\n)+.*?\n\s*port:\s*(\d+)')
    if ($match.Success) { return [int]$match.Groups[1].Value }
    # Fallback: any port: <num>
    $generic = [regex]::Match($raw, '\bport:\s*(\d+)')
    if ($generic.Success) { return [int]$generic.Groups[1].Value }
    return $Default
}

$port = Get-PortFromYaml -Path $configPath -Default 8080

# Optional: Check if GeoIP database exists based on config (simple regex extract)
$geoMatch = [regex]::Match((Get-Content -Raw -Path $configPath), '(?m)^geoIPDBPath:\s*(.+)$')
if ($geoMatch.Success) {
    $dbPath = $geoMatch.Groups[1].Value.Trim()
    if ($dbPath -and -not [System.IO.Path]::IsPathRooted($dbPath)) {
        $dbPath = Join-Path (Split-Path $PSScriptRoot -Parent) $dbPath
    }
    if (-not (Test-Path $dbPath)) {
        Write-Host "Warning: GeoIP database not found at $dbPath" -ForegroundColor Yellow
        Write-Host "The service will run with mock GeoIP data" -ForegroundColor Yellow
    }
}

# Run the application
$hostName = [System.Net.Dns]::GetHostName()
Write-Host "Server will start on http://${hostName}:$port" -ForegroundColor Cyan
go run .\cmd\server\main.go