#!/bin/bash
set -e

PROJECT_ID="agisit-2526-website-1117011"
REGION="europe-west1"
KEY_FILE="./infra/credentials/admin-agisit-2526-website-1117011-36d0289a9692.json"

REPO="microservices"
USE_ARTIFACT_REGISTRY=true
PLATFORM="linux/amd64"
SERVICES_DIR="./services"


if [ -f "$KEY_FILE" ]; then
  echo "Authenticating with Google Cloud..."
  gcloud auth activate-service-account --key-file="$KEY_FILE"
  gcloud auth configure-docker "$REGION-docker.pkg.dev" --quiet
else
  echo "Warning: No credentials found at $KEY_FILE"
  exit 1
fi

echo "\n\nMaking all artifacts\n\n"
make all
echo "\n\nFinished making all artifacts\n\n"

docker buildx inspect default >/dev/null 2>&1 || docker buildx create --use

for service_path in "$SERVICES_DIR"/*; do
    # skip shared directory
    if [ "$(basename "$service_path")" = "shared" ]; then
        echo "Skipping shared directory..."
        continue
    fi
    
    # Skip if not a directory or if it's a hidden file
    if [ ! -d "$service_path" ] || [[ $(basename "$service_path") == .* ]]; then
        echo "Skipping non-directory or hidden file: $(basename "$service_path")"
        continue
    fi
    
    service_name=$(basename "$service_path")
    
    # Check if Dockerfile exists
    if [ ! -f "$service_path/Dockerfile.prod" ]; then
        echo "Skipping $service_name - no Dockerfile.prod found"
        continue
    fi
    
    echo "Building service: $service_name"
    
    if [ "$USE_ARTIFACT_REGISTRY" = true ]; then
        IMAGE_URI="$REGION-docker.pkg.dev/$PROJECT_ID/$REPO/$service_name:latest"
    else
        IMAGE_URI="gcr.io/$PROJECT_ID/$service_name:latest"
    fi
    
    echo "Building image for platform $PLATFORM: $IMAGE_URI"
    docker buildx build \
        --platform "$PLATFORM" \
        -t "$IMAGE_URI" \
        -f "$service_path/Dockerfile.prod" \
        --push services/
    
    echo "Done with $service_name"
    echo "---------------------------"
done

echo "Building service: $migrations"

IMAGE_URI="$REGION-docker.pkg.dev/$PROJECT_ID/$REPO/migrations:latest"
docker buildx build \
  --platform "$PLATFORM" \
  -t "$IMAGE_URI" \
  -f "$migrations/Dockerfile" \
  --push migrations/

echo "All services built and pushed successfully for platform $PLATFORM!"
