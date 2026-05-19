#!/usr/bin/env bash
# Computes affected Bazel test targets and per-subsystem flags.
# Required env: BASE_SHA
# Writes test_targets, proto_changed, ts_changed to $GITHUB_OUTPUT (or stdout).
set -euo pipefail

BASE_SHA="${BASE_SHA:?BASE_SHA required}"
OUT="${GITHUB_OUTPUT:-/dev/stdout}"

CHANGED=$(git diff --name-only "$BASE_SHA" HEAD 2>/dev/null || true)

if [[ -z "$CHANGED" ]]; then
  printf 'test_targets=\nproto_changed=false\nts_changed=false\n' >> "$OUT"
  exit 0
fi

# Global toolchain change → run everything
if echo "$CHANGED" | grep -qE '^(MODULE\.bazel|WORKSPACE|\.bazelversion|go\.mod|go\.sum|pnpm-lock\.yaml|mise\.toml)'; then
  printf 'test_targets=//...\nproto_changed=true\nts_changed=true\n' >> "$OUT"
  exit 0
fi

echo "proto_changed=$(echo "$CHANGED" | grep -q '^proto/'              && echo true || echo false)" >> "$OUT"
echo "ts_changed=$(echo "$CHANGED"    | grep -qE '^(apps/web|libs/ts)/' && echo true || echo false)" >> "$OUT"

# Walk up from each changed file to find its nearest Bazel package
TARGETS=""
while IFS= read -r file; do
  dir=$(dirname "$file")
  while [[ "$dir" != "." && "$dir" != "/" ]]; do
    if [[ -f "$dir/BUILD.bazel" || -f "$dir/BUILD" ]]; then
      TARGETS="$TARGETS //$dir:all"
      break
    fi
    dir=$(dirname "$dir")
  done
done <<< "$CHANGED"

echo "test_targets=${TARGETS# }" >> "$OUT"
