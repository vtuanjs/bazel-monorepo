#!/usr/bin/env bash
# Usage: migrate-and-deploy.sh SERVICE_NAME IMAGE_TAG ENV
# Wraps deploy-service.sh and adds a smoke test after rollout.
set -euo pipefail

SERVICE_NAME="${1:?SERVICE_NAME required}"
IMAGE_TAG="${2:?IMAGE_TAG required}"
ENV="${3:?ENV required}"

REGISTRY="${REGISTRY:-registry.vtuanjsorg.com}"

# Run migrations and deploy
"$(dirname "$0")/deploy-service.sh" "$SERVICE_NAME" "$IMAGE_TAG" "$ENV"

# Smoke test: hit /health on the service
# Assumes cluster-internal DNS is accessible from the runner
NAMESPACE="prod"
case "$ENV" in
  prod)    NAMESPACE="production" ;;
  staging) NAMESPACE="staging" ;;
  dev)     NAMESPACE="dev" ;;
esac

SVC_URL="http://${SERVICE_NAME}.${NAMESPACE}.svc.cluster.local/health"
echo "Smoke testing $SVC_URL ..."

MAX_RETRIES=5
for i in $(seq 1 $MAX_RETRIES); do
  HTTP_STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$SVC_URL" 2>/dev/null || echo "000")
  if [[ "$HTTP_STATUS" == "200" ]]; then
    echo "Smoke test passed for $SERVICE_NAME"
    exit 0
  fi
  echo "Attempt $i/$MAX_RETRIES: got HTTP $HTTP_STATUS, retrying..."
  sleep 5
done

echo "Smoke test FAILED for $SERVICE_NAME after $MAX_RETRIES attempts" >&2
exit 1
