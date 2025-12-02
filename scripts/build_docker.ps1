# build-docker.ps1
param(
    [string]$Version = "latest",
    [string]$Registry = "your-registry.io",
    [string]$AppName = "ip-address-tracker"
)

$ErrorActionPreference = "Stop"

$imageName = "$Registry/${AppName}:$Version"

Write-Host "Building Docker image: $imageName" -ForegroundColor Green

# Build the image
docker build -t $imageName -f deployments\docker\Dockerfile .

if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ Docker image built successfully!" -ForegroundColor Green
    
    # Tag as latest
    docker tag $imageName "$Registry/${AppName}:latest"
    
    Write-Host ""
    Write-Host "Image: $imageName" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "To run locally:" -ForegroundColor Yellow
    Write-Host "  docker run -p 8080:8080 $imageName" -ForegroundColor Gray
    Write-Host ""
    Write-Host "To push to registry:" -ForegroundColor Yellow
    Write-Host "  docker push $imageName" -ForegroundColor Gray
} else {
    Write-Host "✗ Docker build failed!" -ForegroundColor Red
    exit 1
}