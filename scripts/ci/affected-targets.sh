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

# Map each changed file to its top-level app or Go lib, then test the whole subtree.
# Bazel's caching means unchanged packages won't re-run.
declare -A SEEN
TARGETS=""
LIB_PKGS=""  # libs are tracked separately so we can expand to their rdeps below
while IFS= read -r file; do
  case "$file" in
    apps/web/*|libs/ts/*|proto/*) continue ;;  # handled by ts_changed / proto_changed flags
    apps/*)    pkg=$(echo "$file" | cut -d/ -f1-2) ;;  # apps/<name>
    libs/go/*) pkg=$(echo "$file" | cut -d/ -f1-3) ;;  # libs/go/<name>
    *) continue ;;  # deploy/, scripts/, .github/ etc. don't have Bazel test targets
  esac
  if [[ -z "${SEEN[$pkg]+x}" ]]; then
    SEEN[$pkg]=1
    case "$file" in
      libs/go/*) LIB_PKGS="$LIB_PKGS //$pkg/..." ;;
      *)         TARGETS="$TARGETS //$pkg/..." ;;
    esac
  fi
done <<< "$CHANGED"

# A lib change must also retest every app that imports it — testing only the lib
# itself would miss breakages in callers. Bazel's rdeps() gives us the full
# reverse-dependency set in one query, batching all changed libs into a single call.
# Falls back to testing the lib subtree directly if the query fails (e.g. cold runner).
if [[ -n "$LIB_PKGS" ]]; then
  UNION=$(echo "$LIB_PKGS" | xargs | sed 's/ / + /g')  # "//a/... + //b/..." query union syntax
  RDEP_TESTS=$(bazel query "tests(rdeps(//..., $UNION))" 2>/dev/null | tr '\n' ' ' || true)
  if [[ -n "$RDEP_TESTS" ]]; then
    TARGETS="$TARGETS $RDEP_TESTS"
  else
    TARGETS="$TARGETS $LIB_PKGS"
  fi
fi

echo "test_targets=${TARGETS# }" >> "$OUT"
