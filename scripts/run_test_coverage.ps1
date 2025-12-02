# Run all tests
param(
	[string]$PackagePattern = ".\...",
	[string]$CoverProfile = "coverage.out",
	[string]$CoverHTML = "coverage.html",
	[switch]$Open,
	[switch]$Race
)

$ErrorActionPreference = "Stop"

# Resolve workspace root from script location
$ScriptRoot = Split-Path -Path $MyInvocation.MyCommand.Path -Parent
$WorkspaceRoot = Resolve-Path "$ScriptRoot\.." | Select-Object -ExpandProperty Path

# Normalize output paths relative to workspace root if not absolute
if (-not [System.IO.Path]::IsPathRooted($CoverProfile)) {
    $CoverProfile = Join-Path $WorkspaceRoot $CoverProfile
}
if (-not [System.IO.Path]::IsPathRooted($CoverHTML)) {
    $CoverHTML = Join-Path $WorkspaceRoot $CoverHTML
}

Write-Host "Running Go tests with coverage..." -ForegroundColor Cyan
Write-Host "Package pattern: $PackagePattern" -ForegroundColor DarkGray
Write-Host "Cover profile:  $CoverProfile" -ForegroundColor DarkGray

try {
	Push-Location $WorkspaceRoot
	$raceArg = $null
	if ($Race) {
		# Race detector requires CGO enabled and a working C toolchain on Windows
		$env:CGO_ENABLED = "1"
		$raceArg = "-race"
		Write-Host "Running with race detector (CGO_ENABLED=1)" -ForegroundColor DarkGray
	}

	go test -v $raceArg -coverprofile=$CoverProfile $PackagePattern
} catch {
	Write-Error "Tests failed: $($_.Exception.Message)"; exit 1
}
finally {
	Pop-Location
}

# Generate coverage report
try {
	if (-not (Test-Path $CoverProfile)) {
		Write-Warning "Coverage profile not found at '$CoverProfile'. No tests detected; creating an empty coverage profile."
		"mode: set" | Out-File -FilePath $CoverProfile -Encoding ascii -Force
	}
	go tool cover -html=$CoverProfile -o $CoverHTML
} catch {
	Write-Error "Failed to generate coverage report: $($_.Exception.Message)"; exit 1
}

# Open coverage report in browser
if ($Open) {
	Write-Host "Opening coverage report: $CoverHTML" -ForegroundColor Green
	Start-Process $CoverHTML | Out-Null
} else {
	if (Test-Path $CoverHTML) {
		Write-Host "Coverage report generated at: $CoverHTML" -ForegroundColor Green
	} else {
		Write-Warning "Coverage HTML not found at $CoverHTML. Check for errors above."
	}
}