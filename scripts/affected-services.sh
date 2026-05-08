#!/usr/bin/env bash
# Usage: affected-services.sh BASE_SHA HEAD_SHA
# Outputs: JSON array of affected service names, e.g. ["api-gateway","payments"]
set -euo pipefail

BASE_SHA="${1:?BASE_SHA required}"
HEAD_SHA="${2:-HEAD}"

# Get changed files between the two SHAs
CHANGED_FILES=$(git diff --name-only "$BASE_SHA" "$HEAD_SHA" 2>/dev/null || echo "")

if [[ -z "$CHANGED_FILES" ]]; then
  echo "[]"
  exit 0
fi

# Convert changed files to Bazel targets
CHANGED_TARGETS=""
while IFS= read -r file; do
  dir=$(dirname "$file")
  # Walk up until we find a BUILD.bazel or BUILD
  while [[ "$dir" != "." && "$dir" != "/" ]]; do
    if [[ -f "$dir/BUILD.bazel" || -f "$dir/BUILD" ]]; then
      CHANGED_TARGETS="$CHANGED_TARGETS //$dir:all"
      break
    fi
    dir=$(dirname "$dir")
  done
done <<< "$CHANGED_FILES"

if [[ -z "$CHANGED_TARGETS" ]]; then
  echo "[]"
  exit 0
fi

# Find oci_push targets that are affected (reverse deps of the changed targets)
# shellcheck disable=SC2086
AFFECTED_PUSH=$(bazel query \
  "kind('oci_push', rdeps(//..., set($CHANGED_TARGETS)))" \
  --output=label 2>/dev/null || echo "")

# Extract service names from target labels like //apps/api-gateway:push
SERVICES=()
while IFS= read -r label; do
  if [[ "$label" =~ ^//apps/([^:]+):push$ ]]; then
    SERVICES+=("${BASH_REMATCH[1]}")
  fi
done <<< "$AFFECTED_PUSH"

# Output as JSON array
if [[ ${#SERVICES[@]} -eq 0 ]]; then
  echo "[]"
else
  printf '%s\n' "${SERVICES[@]}" | jq -R . | jq -sc .
fi
