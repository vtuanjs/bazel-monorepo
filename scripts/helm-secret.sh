#!/usr/bin/env bash
# Usage: helm-secret.sh ENV SERVICE
# Decrypt deploy/helm/values/<env>/<service>/.env.enc and store as a K8s Secret.
# SOPS_AGE_KEY must be set in CI; locally SOPS uses default key discovery.
set -euo pipefail

ENV="${1:?ENV required}"
SERVICE="${2:?SERVICE required}"

source "$(dirname "$0")/resolve-env.sh"

SRC="deploy/helm/values/${ENV}/${SERVICE}/.env.enc"
[[ -f "$SRC" ]] || { echo "Error: $SRC not found" >&2; exit 1; }

# CI: SOPS_AGE_KEY secret (string) → written to a temp file for SOPS to read.
# Local: SOPS uses its default key discovery (~/.config/sops/age/keys.txt).
key_file=""
if [[ -n "${SOPS_AGE_KEY:-}" && -z "${SOPS_AGE_KEY_FILE:-}" ]]; then
  key_file=$(mktemp /tmp/age-key.XXXXXX.txt)
  echo "$SOPS_AGE_KEY" > "$key_file"
  export SOPS_AGE_KEY_FILE="$key_file"
fi

tmp=$(mktemp /tmp/helm-secrets.XXXXXX.env)
trap "rm -f $tmp ${key_file:-}" EXIT

if grep -q 'sops_version=' "$SRC"; then
    sops --decrypt --input-type dotenv --output-type dotenv "$SRC" > "$tmp"
else
    cp "$SRC" "$tmp"
fi

kubectl create secret generic "${SERVICE}-secrets" \
  --from-env-file="$tmp" \
  --namespace "$NAMESPACE" \
  --dry-run=client -o yaml | kubectl apply -f -
