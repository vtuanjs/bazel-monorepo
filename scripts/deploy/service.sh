#!/usr/bin/env bash
# Usage: deploy-service.sh SERVICE_NAME IMAGE_TAG CLUSTER NAMESPACE [--smoke-test]
# Deploys a service via Helm. Supported clusters:
#   local  — kind cluster (no cloud creds needed)
#   cloud  — remote cluster (CLOUD_KUBE_CONTEXT must be set)
# Pass "-" as IMAGE_TAG to use the default from the Helm values file.
set -euo pipefail

SERVICE_NAME="${1:?SERVICE_NAME required}"
IMAGE_TAG="${2:?IMAGE_TAG required}"
CLUSTER="${3:?CLUSTER required}"
NAMESPACE="${4:?NAMESPACE required}"
SMOKE_TEST=false
[[ "${5:-}" == "--smoke-test" ]] && SMOKE_TEST=true

source "$(dirname "$0")/resolve-env.sh"

echo "Deploying $SERVICE_NAME @ $IMAGE_TAG to $CLUSTER/$NAMESPACE"

# Create K8s Secret from .env.enc (delegates to secret.sh)
"$(dirname "$0")/secret.sh" "$CLUSTER" "$NAMESPACE" "$SERVICE_NAME" || true

# Auto-detect migrations directory: apps/<svc>/migrations/ or apps/<svc>/sql/migration/
migration_dir=""
if [[ -d "apps/${SERVICE_NAME}/migrations" ]]; then
  migration_dir="apps/${SERVICE_NAME}/migrations"
elif [[ -d "apps/${SERVICE_NAME}/sql/migration" ]]; then
  migration_dir="apps/${SERVICE_NAME}/sql/migration"
fi

if [[ -n "$migration_dir" ]]; then
  kubectl --context "$KUBE_CONTEXT" create namespace "$NAMESPACE" --dry-run=client -o yaml \
    | kubectl --context "$KUBE_CONTEXT" apply -f -
  kubectl --context "$KUBE_CONTEXT" create configmap "${SERVICE_NAME}-migrations" \
    --from-file="$migration_dir" \
    --namespace "$NAMESPACE" \
    --dry-run=client -o yaml \
    | kubectl --context "$KUBE_CONTEXT" apply -f -
  if [[ "$CLUSTER" == "local" ]]; then
    docker pull --platform linux/amd64 kukymbr/goose-docker:latest
    kind load docker-image kukymbr/goose-docker:latest --name vtuanjsorg
  fi
fi

# Image tag override (skip when "-" to use values file default)
tag_args=()
if [[ "$IMAGE_TAG" != "-" ]]; then
  tag_args=(--set "image.tag=$IMAGE_TAG")
fi

# Helm flags: --atomic for preprod/prod
helm_flags=(--install --create-namespace)
case "$NAMESPACE" in
  preprod|prod) helm_flags+=(--atomic --timeout=300s) ;;
esac

helm upgrade "${helm_flags[@]}" "$SERVICE_NAME" deploy/helm/charts/service \
  --kube-context "$KUBE_CONTEXT" \
  --namespace "$NAMESPACE" \
  -f "deploy/helm/values/${CLUSTER}/${NAMESPACE}/${SERVICE_NAME}/values.yaml" \
  ${tag_args[@]+"${tag_args[@]}"}

echo "Deployed $SERVICE_NAME @ $IMAGE_TAG to $CLUSTER/$NAMESPACE successfully"

if $SMOKE_TEST; then
  SVC_URL="http://${SERVICE_NAME}.${NAMESPACE}.svc.cluster.local/healthz"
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
fi
