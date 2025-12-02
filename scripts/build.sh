#!/bin/bash

set -e

APP_NAME="ip-tracker-service"
VERSION=${1:-latest}
REGISTRY=${2:-your-registry.io}

echo "Building ${APP_NAME}:${VERSION}..."

# Build the Go application
echo "Step 1: Building Go binary..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o bin/server cmd/server/main.go

# Build Docker image
echo "Step 2: Building Docker image..."
docker build -t ${REGISTRY}/${APP_NAME}:${VERSION} -f deployments/docker/Dockerfile .

# Tag as latest
docker tag ${REGISTRY}/${APP_NAME}:${VERSION} ${REGISTRY}/${APP_NAME}:latest

echo "Build completed successfully!"
echo "Image: ${REGISTRY}/${APP_NAME}:${VERSION}"