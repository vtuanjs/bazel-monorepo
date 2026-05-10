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
ENV_FILE="deploy/helm/values/${VALUES_ENV}/${SERVICE_NAME}/.env.enc"

echo "Deploying $SERVICE_NAME @ $SHA to $NAMESPACE"

# CI: SOPS_AGE_KEY secret (string) → written to a temp file for SOPS to read.
# Local: SOPS uses its default key discovery (~/.config/sops/age/keys.txt).
key_file=""
if [[ -n "${SOPS_AGE_KEY:-}" && -z "${SOPS_AGE_KEY_FILE:-}" ]]; then
  key_file=$(mktemp /tmp/age-key.XXXXXX.txt)
  echo "$SOPS_AGE_KEY" > "$key_file"
  export SOPS_AGE_KEY_FILE="$key_file"
fi

tmp=$(mktemp /tmp/deploy-secrets.XXXXXX.env)
trap "rm -f $tmp ${key_file:-}" EXIT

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

# Decrypt .env.enc → K8s Secret with flat env vars.
# SOPS_AGE_KEY (private key string) or SOPS_AGE_KEY_FILE must be set in CI.
if grep -q 'sops_version=' "$ENV_FILE"; then
  sops --decrypt --input-type dotenv --output-type dotenv "$ENV_FILE" > "$tmp"
else
  cp "$ENV_FILE" "$tmp"
fi

kubectl create secret generic "${SERVICE_NAME}-secrets" \
  --from-env-file="$tmp" \
  --namespace "$NAMESPACE" \
  --dry-run=client -o yaml | kubectl apply -f -

# Roll out new image via Helm.
# --atomic: auto-rollback the release if the rollout fails.
helm upgrade "$SERVICE_NAME" deploy/helm/charts/service \
  --namespace "$NAMESPACE" \
  -f "deploy/helm/values/${VALUES_ENV}/${SERVICE_NAME}/values.yaml" \
  --set image.tag="$SHA" \
  --atomic \
  --timeout=300s

echo "Deployed $SERVICE_NAME @ $SHA to $NAMESPACE successfully"
