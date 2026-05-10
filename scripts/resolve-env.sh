#!/usr/bin/env bash
# Shared environment resolution for deploy scripts.
# Source this file — it validates $ENV and sets NAMESPACE.
#
# Convention: namespace = env name. No mapping needed.
#   deploy/helm/values/<env>/<service>/values.yaml
#
# Usage (from another script):
#   ENV="kind"
#   source "$(dirname "$0")/resolve-env.sh"

: "${ENV:?ENV must be set before sourcing resolve-env.sh}"

case "$ENV" in
  kind|develop|staging|prod) ;;
  *) echo "Unknown env: $ENV — expected: kind, develop, staging, prod" >&2; exit 1 ;;
esac

NAMESPACE="$ENV"
