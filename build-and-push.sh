#!/bin/bash

# DNS Manager - Build and Push multi-architecture images to Docker Hub
# Usage: ./build-and-push.sh [version]

set -e

VERSION=${1:-latest}
DOCKER_USERNAME="jacyli"
IMAGE_NAME="dns-mng"
PLATFORMS="linux/amd64,linux/arm64"
BUILDER_NAME="dns-mng-multiarch"

BACKEND_IMAGE="${DOCKER_USERNAME}/${IMAGE_NAME}:backend"
BACKEND_VERSION_IMAGE="${DOCKER_USERNAME}/${IMAGE_NAME}:backend-${VERSION}"
FRONTEND_IMAGE="${DOCKER_USERNAME}/${IMAGE_NAME}:frontend"
FRONTEND_VERSION_IMAGE="${DOCKER_USERNAME}/${IMAGE_NAME}:frontend-${VERSION}"

echo "Building multi-architecture DNS Manager images..."
echo "Version: ${VERSION}"
echo "Platforms: ${PLATFORMS}"
echo ""

echo "Logging in to Docker Hub..."
docker login

echo "Preparing multi-architecture Buildx builder..."
docker buildx inspect "${BUILDER_NAME}" >/dev/null 2>&1 || docker buildx create --name "${BUILDER_NAME}" --driver docker-container --use
docker buildx use "${BUILDER_NAME}"
docker buildx inspect --bootstrap

echo "Building and pushing backend image..."
docker buildx build \
  --platform "${PLATFORMS}" \
  --push \
  -t "${BACKEND_VERSION_IMAGE}" \
  -t "${BACKEND_IMAGE}" \
  ./backend

echo "Building and pushing frontend image..."
docker buildx build \
  --platform "${PLATFORMS}" \
  --push \
  -t "${FRONTEND_VERSION_IMAGE}" \
  -t "${FRONTEND_IMAGE}" \
  ./frontend

echo ""
echo "All multi-architecture images pushed successfully."
echo "Backend:  ${BACKEND_VERSION_IMAGE}"
echo "Backend:  ${BACKEND_IMAGE}"
echo "Frontend: ${FRONTEND_VERSION_IMAGE}"
echo "Frontend: ${FRONTEND_IMAGE}"
echo ""
echo "To use the images:"
echo "  docker-compose pull"
echo "  docker-compose up -d"
