#!/usr/bin/env bash
set -euo pipefail

# build-docker.sh (WSL/Linux)
# Usage:
#   ./scripts/build_docker.sh -v <version> -r <registry> -a <appName> [-f <Dockerfile>] [-c <context>] [--buildx] [--platforms linux/amd64,linux/arm64]
# Defaults:
#   version=latest, registry=your-registry.io, appName=ip-address-tracker, Dockerfile=deployments/docker/Dockerfile, context=.

VERSION="latest"
REGISTRY="your-registry.io"
APP_NAME="ip-address-tracker"
DOCKERFILE="deployments/docker/Dockerfile"
CONTEXT="."
USE_BUILDX="false"
PLATFORMS="linux/amd64"

while [[ $# -gt 0 ]]; do
  case "$1" in
    -v|--version)
      VERSION="$2"; shift 2;;
    -r|--registry)
      REGISTRY="$2"; shift 2;;
    -a|--appName|--app-name)
      APP_NAME="$2"; shift 2;;
    -f|--file|--dockerfile)
      DOCKERFILE="$2"; shift 2;;
    -c|--context)
      CONTEXT="$2"; shift 2;;
    --buildx)
      USE_BUILDX="true"; shift;;
    --platforms)
      PLATFORMS="$2"; shift 2;;
    -h|--help)
      echo "Usage: $0 [-v version] [-r registry] [-a appName] [-f Dockerfile] [-c context] [--buildx] [--platforms linux/amd64]"; exit 0;;
    *)
      echo "Unknown argument: $1"; exit 1;;
  esac
done

# Resolve repo root (script directory -> parent)
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
DF_PATH="${REPO_ROOT}/${DOCKERFILE}"
CTX_PATH="${REPO_ROOT}/${CONTEXT}"

if [[ ! -f "${DF_PATH}" ]]; then
  echo "✗ Dockerfile not found: ${DF_PATH}" >&2
  exit 1
fi

if [[ ! -d "${CTX_PATH}" ]]; then
  echo "✗ Build context not found: ${CTX_PATH}" >&2
  exit 1
fi

IMAGE_NAME="${REGISTRY}/${APP_NAME}:${VERSION}"

echo "Building Docker image: ${IMAGE_NAME}" 
export DOCKER_BUILDKIT=1

if [[ "${USE_BUILDX}" == "true" ]]; then
  CMD=(docker buildx build --platform "${PLATFORMS}" -t "${IMAGE_NAME}" -f "${DF_PATH}" "${CTX_PATH}")
else
  CMD=(docker build -t "${IMAGE_NAME}" -f "${DF_PATH}" "${CTX_PATH}")
fi

echo "Executing: ${CMD[*]}"
"${CMD[@]}"

# If buildx was used, image might require --load to be available locally
if [[ "${USE_BUILDX}" == "true" ]]; then
  echo "Note: For local docker usage, you may need --load (e.g., docker buildx build --load ...)"
fi

echo "✓ Docker image built successfully!"

# Tag as latest (skip if already latest)
if [[ "${VERSION}" != "latest" ]]; then
  LATEST_NAME="${REGISTRY}/${APP_NAME}:latest"
  docker tag "${IMAGE_NAME}" "${LATEST_NAME}"
fi

# Helpful tips
echo
echo "Image: ${IMAGE_NAME}"
echo
echo "To run locally:" 
# Use 8080 to align with current app config; adjust if needed
echo "  docker run -p 8080:8080 ${IMAGE_NAME}" 
echo
echo "To push to registry:" 
echo "  docker push ${IMAGE_NAME}" 
