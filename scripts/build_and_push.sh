#!/bin/bash
set -e

# === CONFIGURATION ===
PROJECT_ID="agisit-2526-website-1117011"
REGION="us-west1"  # e.g., us-central1, europe-west1
REPO="microservices"        # For Artifact Registry (change if using GCR)
USE_ARTIFACT_REGISTRY=true  # set to false if using old gcr.io

# === BUILD AND PUSH LOOP ===
SERVICES_DIR="./services"

for service_path in "$SERVICES_DIR"/*; do
  if [ -d "$service_path" ]; then
    service_name=$(basename "$service_path")
    echo "🚧 Building service: $service_name"

    if [ "$USE_ARTIFACT_REGISTRY" = true ]; then
      IMAGE_URI="$REGION-docker.pkg.dev/$PROJECT_ID/$REPO/$service_name:latest"
    else
      IMAGE_URI="gcr.io/$PROJECT_ID/$service_name:latest"
    fi

    echo "🔨 Building image: $IMAGE_URI"
    docker build -t "$IMAGE_URI" "$service_path"

    echo "⬆️  Pushing image: $IMAGE_URI"
    docker push "$IMAGE_URI"

    echo "✅ Done with $service_name"
    echo "---------------------------"
  fi
done

echo "🎉 All services built and pushed successfully!"

