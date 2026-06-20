#!/usr/bin/env bash
# Shared environment resolution for deploy scripts.
# Source this file — it validates CLUSTER+NAMESPACE and sets KUBE_CONTEXT.
#
# Clusters and their valid namespaces:
#   local  → develop                  (kind cluster, no cloud creds needed)
#   cloud  → develop, preprod, prod   (remote cluster; CLOUD_KUBE_CONTEXT must be set)
#
# Values live at: deployments/helm/values/<cluster>/<namespace>/<service>/
#
# Usage (from another script):
#   CLUSTER="local" NAMESPACE="develop"
#   source "$(dirname "$0")/resolve-env.sh"

: "${CLUSTER:?CLUSTER must be set before sourcing resolve-env.sh}"
: "${NAMESPACE:?NAMESPACE must be set before sourcing resolve-env.sh}"

case "$CLUSTER" in
  local)
    KUBE_CONTEXT="kind-vtuanjsorg"
    case "$NAMESPACE" in
      develop) ;;
      *) echo "local cluster only supports namespace: develop" >&2; exit 1 ;;
    esac
    ;;
  cloud)
    KUBE_CONTEXT="${CLOUD_KUBE_CONTEXT:?CLOUD_KUBE_CONTEXT env var must be set for cloud cluster}"
    case "$NAMESPACE" in
      develop|preprod|prod) ;;
      *) echo "cloud cluster supports namespaces: develop, preprod, prod" >&2; exit 1 ;;
    esac
    ;;
  *)
    echo "Unknown cluster: $CLUSTER — expected: local, cloud" >&2
    exit 1
    ;;
esac
