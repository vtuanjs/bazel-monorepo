#!/usr/bin/env bash
set -euo pipefail

echo "==> vtuanjsorg monorepo bootstrap"

if ! command -v mise &>/dev/null; then
  echo "ERROR: mise is not installed."
  echo "Install it with:  curl https://mise.run | sh"
  echo "Then add to your shell (see https://mise.jdx.dev/getting-started.html)"
  exit 1
fi

echo "==> Installing toolchains via mise..."
mise install

echo "==> Installing JS dependencies..."
pnpm install

echo "==> Initialising Bazel..."
bazel info > /dev/null

echo "==> Generating Go BUILD files..."
bazel run //:gazelle

echo "==> Checking Docker daemon..."
if ! docker info &>/dev/null; then
  echo "ERROR: Docker daemon is not running. Start Docker Desktop (or Docker Engine) and try again."
  exit 1
fi

echo "==> Logging into container registry..."
echo "  registry: registry.vtuanjsorg.com"
echo "  (skip with Ctrl+C if you don't have credentials yet)"
docker login registry.vtuanjsorg.com || true

echo "==> Pulling infrastructure images..."
docker compose pull postgres redis nats

echo ""
echo "==> Setup complete!"
echo ""
echo "  Next steps:"
echo "    just doctor          # verify everything is healthy"
echo "    just deps            # start local infrastructure"
echo "    just check           # build and test everything"
