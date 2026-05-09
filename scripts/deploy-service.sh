#!/usr/bin/env bash
# Usage: deploy-service.sh SERVICE_NAME SHA ENV
set -euo pipefail

SERVICE_NAME="${1:?SERVICE_NAME required}"
SHA="${2:?SHA required}"
ENV="${3:?ENV required}"

case "$ENV" in
  prod)    NAMESPACE="production"; VALUES_ENV="develop" ;;
  staging) NAMESPACE="staging";    VALUES_ENV="develop" ;;
  dev)     NAMESPACE="dev";        VALUES_ENV="kind"    ;;
  *)       echo "Unknown env: $ENV" >&2; exit 1 ;;
esac

REGISTRY="${REGISTRY:-registry.vtuanjsorg.com}"
SECRETS_FILE="deploy/helm/values/${VALUES_ENV}/${SERVICE_NAME}/secrets.enc.yaml"

echo "Deploying $SERVICE_NAME @ $SHA to $NAMESPACE"

# Run migrations
JOB_YAML=$(SERVICE_NAME="$SERVICE_NAME" IMAGE_TAG="$SHA" NAMESPACE="$NAMESPACE" REGISTRY="$REGISTRY" \
  envsubst < "$(dirname "$0")/../deploy/migrate-job.yaml.tmpl")

echo "$JOB_YAML" | kubectl apply -f -
kubectl wait --for=condition=complete \
  "job/${SERVICE_NAME}-migrate-${SHA}" \
  -n "$NAMESPACE" \
  --timeout=300s || {
    kubectl logs -l "job-name=${SERVICE_NAME}-migrate-${SHA}" -n "$NAMESPACE"
    exit 1
  }

# Sync K8s Secret: encrypted secrets content + age private key.
# SOPS_AGE_KEY must be set as a CI secret variable.
if [[ -f "$SECRETS_FILE" ]]; then
  kubectl create secret generic "${SERVICE_NAME}-secrets" \
    --from-file=secrets.yaml="$SECRETS_FILE" \
    --from-literal=age-key="${SOPS_AGE_KEY:?SOPS_AGE_KEY is not set}" \
    --namespace "$NAMESPACE" \
    --dry-run=client -o yaml | kubectl apply -f -
fi

# Roll out new image via Helm.
# --atomic: auto-rollback the release if the rollout fails.
helm upgrade "$SERVICE_NAME" deploy/helm/charts/service \
  --namespace "$NAMESPACE" \
  -f "deploy/helm/values/${VALUES_ENV}/${SERVICE_NAME}/values.yaml" \
  --set-file "config.common=deploy/helm/values/${VALUES_ENV}/common.yaml" \
  --set-file "config.configs=deploy/helm/values/${VALUES_ENV}/${SERVICE_NAME}/configs.yaml" \
  --set image.tag="$SHA" \
  --atomic \
  --timeout=300s

echo "Deployed $SERVICE_NAME @ $SHA to $NAMESPACE successfully"
