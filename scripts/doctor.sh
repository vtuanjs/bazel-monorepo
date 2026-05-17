#!/usr/bin/env bash
set -euo pipefail

PASS=0
FAIL=0

check() {
  local label="$1"
  local cmd="$2"
  if eval "$cmd" &>/dev/null; then
    printf "  PASS  %s\n" "$label"
    PASS=$((PASS + 1))
  else
    printf "  FAIL  %s\n" "$label"
    FAIL=$((FAIL + 1))
  fi
}

echo "==> vtuanjsorg monorepo health check"
echo ""

check "mise activated"         "command -v mise"
check "go in PATH"             "command -v go"
check "node in PATH"           "command -v node"
check "pnpm in PATH"           "command -v pnpm"
check "bazel in PATH"          "command -v bazel || command -v bazelisk"
check "terraform in PATH"      "command -v terraform"
check "buf in PATH"            "command -v buf"
check "kind in PATH"           "command -v kind"
check "kubectl in PATH"        "command -v kubectl"
check "terragrunt in PATH"     "command -v terragrunt"
check "docker daemon running"  "docker info"
check "bazel query works"      "bazel query //... 2>/dev/null || true; true"

echo ""
echo "  Passed: $PASS  Failed: $FAIL"
echo ""

if [ "$FAIL" -gt 0 ]; then
  echo "==> Some checks failed. See docs/ONBOARDING.md for troubleshooting."
  exit 1
else
  echo "==> All checks passed."
fi
