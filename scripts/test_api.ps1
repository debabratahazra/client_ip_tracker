# .\scripts\test-api.ps1
param(
    [string]$BaseUrl = "http://localhost:8080"
)

$ErrorActionPreference = "Stop"

Write-Host "Testing IP Tracker Service API..." -ForegroundColor Green
Write-Host "Base URL: $BaseUrl" -ForegroundColor Cyan
Write-Host ""

# Test 1: Health Check
Write-Host "Test 1: Health Check" -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$BaseUrl/health" -Method Get
    Write-Host "✓ Health check passed" -ForegroundColor Green
    Write-Host ($response | ConvertTo-Json) -ForegroundColor Gray
}
catch {
    Write-Host "✗ Health check failed: $_" -ForegroundColor Red
}
Write-Host ""

# Test 2: Submit Data with Public IP
Write-Host "Test 2: Submit Data (Public IP)" -ForegroundColor Yellow
$body = @{
    message = "Test from Windows"
    data    = @{
        source    = "windows-test"
        timestamp = (Get-Date).ToString("o")
    }
} | ConvertTo-Json

$headers = @{
    "Content-Type"    = "application/json"
    "X-Forwarded-For" = "8.8.8.8"
}

try {
    $response = Invoke-RestMethod -Uri "$BaseUrl/api/v1/data" -Method Post -Body $body -Headers $headers
    Write-Host "✓ Data submission passed" -ForegroundColor Green
    Write-Host ($response | ConvertTo-Json -Depth 5) -ForegroundColor Gray
    $recordId = $response.data.record_id
}
catch {
    Write-Host "✗ Data submission failed: $_" -ForegroundColor Red
}
Write-Host ""

# Test 3: Submit Data with Private IP
Write-Host "Test 3: Submit Data (Private IP)" -ForegroundColor Yellow
$headers["X-Forwarded-For"] = "192.168.1.100"

try {
    $response = Invoke-RestMethod -Uri "$BaseUrl/api/v1/data" -Method Post -Body $body -Headers $headers
    Write-Host "✓ Private IP test passed" -ForegroundColor Green
    Write-Host ($response | ConvertTo-Json -Depth 5) -ForegroundColor Gray
}
catch {
    Write-Host "✗ Private IP test failed: $_" -ForegroundColor Red
}
Write-Host ""

# Test 4: Get Statistics
Write-Host "Test 4: Get Statistics" -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$BaseUrl/api/v1/stats" -Method Get
    Write-Host "✓ Statistics retrieval passed" -ForegroundColor Green
    Write-Host ($response | ConvertTo-Json -Depth 5) -ForegroundColor Gray
}
catch {
    Write-Host "✗ Statistics retrieval failed: $_" -ForegroundColor Red
}
Write-Host ""

# Test 5: Get Specific Record
if ($recordId) {
    Write-Host "Test 5: Get Specific Record" -ForegroundColor Yellow
    try {
        $response = Invoke-RestMethod -Uri "$BaseUrl/api/v1/data/$recordId" -Method Get
        Write-Host "✓ Record retrieval passed" -ForegroundColor Green
        Write-Host ($response | ConvertTo-Json -Depth 5) -ForegroundColor Gray
    }
    catch {
        Write-Host "✗ Record retrieval failed: $_" -ForegroundColor Red
    }
}

Write-Host ""
Write-Host "Testing completed!" -ForegroundColor Green