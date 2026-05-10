#!/usr/bin/env bash
# Usage: deploy-service.sh SERVICE_NAME IMAGE_TAG ENV [--smoke-test]
# Deploys a service via Helm. Supports all environments:
#   kind              — local kind cluster
#   develop, staging, prod — remote clusters
# Pass "-" as IMAGE_TAG to use the default from the Helm values file.
set -euo pipefail

SERVICE_NAME="${1:?SERVICE_NAME required}"
IMAGE_TAG="${2:?IMAGE_TAG required}"
ENV="${3:?ENV required}"
SMOKE_TEST=false
[[ "${4:-}" == "--smoke-test" ]] && SMOKE_TEST=true

source "$(dirname "$0")/resolve-env.sh"

echo "Deploying $SERVICE_NAME @ $IMAGE_TAG to $NAMESPACE"

# Create K8s Secret from .env.enc (delegates to helm-secret.sh)
"$(dirname "$0")/helm-secret.sh" "$ENV" "$SERVICE_NAME" || true

# Build --set-file args for each SQL migration file.
# Helm passes these into the migrate-configmap.yaml hook template.
migration_args=()
if [[ -d "apps/${SERVICE_NAME}/migrations" ]]; then
  for f in apps/${SERVICE_NAME}/migrations/*.sql; do
    [[ -f "$f" ]] || continue
    fname=$(basename "$f")
    key=$(echo "$fname" | sed 's/\./\\./g')
    migration_args+=("--set-file" "migration.files.${key}=${f}")
  done
fi

# Load goose image into kind when migrations exist
if [[ "$ENV" == "kind" ]] && [[ ${#migration_args[@]} -gt 0 ]]; then
  kind load docker-image vtuanjsorg/goose:local --name vtuanjsorg 2>/dev/null || true
fi

# Image tag override (skip when "-" to use values file default)
tag_args=()
if [[ "$IMAGE_TAG" != "-" ]]; then
  tag_args=(--set "image.tag=$IMAGE_TAG")
fi

# Helm flags: --atomic for CI environments
helm_flags=(--install --create-namespace)
case "$ENV" in
  prod|staging) helm_flags+=(--atomic --timeout=300s) ;;
esac

# Roll out via Helm.
# The pre-install/pre-upgrade hooks (ConfigMap weight=-1, Job weight=0) run first.
helm upgrade "${helm_flags[@]}" "$SERVICE_NAME" deploy/helm/charts/service \
  --namespace "$NAMESPACE" \
  -f "deploy/helm/values/${ENV}/${SERVICE_NAME}/values.yaml" \
  ${tag_args[@]+"${tag_args[@]}"} \
  ${migration_args[@]+"${migration_args[@]}"}

echo "Deployed $SERVICE_NAME @ $IMAGE_TAG to $NAMESPACE successfully"

# Smoke test (optional, typically used in CI)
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
