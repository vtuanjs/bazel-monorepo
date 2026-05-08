#!/usr/bin/env bash
# Usage: deploy-service.sh SERVICE_NAME SHA ENV
set -euo pipefail

SERVICE_NAME="${1:?SERVICE_NAME required}"
SHA="${2:?SHA required}"
ENV="${3:?ENV required}"

case "$ENV" in
  prod)    NAMESPACE="production" ;;
  staging) NAMESPACE="staging" ;;
  dev)     NAMESPACE="dev" ;;
  *)       echo "Unknown env: $ENV" >&2; exit 1 ;;
esac

IMAGE_TAG="$SHA"
REGISTRY="${REGISTRY:-registry.vtuanjsorg.com}"

echo "Deploying $SERVICE_NAME @ $SHA to $NAMESPACE"

# Run migrations
JOB_YAML=$(SERVICE_NAME="$SERVICE_NAME" IMAGE_TAG="$IMAGE_TAG" NAMESPACE="$NAMESPACE" REGISTRY="$REGISTRY" \
  envsubst < "$(dirname "$0")/../deploy/migrate-job.yaml.tmpl")

echo "$JOB_YAML" | kubectl apply -f -
kubectl wait --for=condition=complete \
  "job/${SERVICE_NAME}-migrate-${IMAGE_TAG}" \
  -n "$NAMESPACE" \
  --timeout=300s || {
    kubectl logs -l "job-name=${SERVICE_NAME}-migrate-${IMAGE_TAG}" -n "$NAMESPACE"
    exit 1
  }

# Roll out new image
kubectl set image "deployment/${SERVICE_NAME}" \
  "${SERVICE_NAME}=${REGISTRY}/${SERVICE_NAME}:${SHA}" \
  -n "$NAMESPACE"

kubectl rollout status "deployment/${SERVICE_NAME}" \
  -n "$NAMESPACE" \
  --timeout=300s || {
    kubectl rollout undo "deployment/${SERVICE_NAME}" -n "$NAMESPACE"
    exit 1
  }

echo "Deployed $SERVICE_NAME @ $SHA to $NAMESPACE successfully"
