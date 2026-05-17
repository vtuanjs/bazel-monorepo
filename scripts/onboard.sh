#!/usr/bin/env bash
set -euo pipefail

echo "==> vtuanjsorg monorepo bootstrap"

if ! command -v mise &>/dev/null; then
  echo "==> Installing mise..."
  curl https://mise.run | sh
  export PATH="$HOME/.local/bin:$PATH"
fi

# Add mise activation to shell profile (idempotent)
SHELL_RC=""
if [ -f ~/.zshrc ]; then
  SHELL_RC=~/.zshrc
elif [ -f ~/.bashrc ]; then
  SHELL_RC=~/.bashrc
fi
if [ -n "$SHELL_RC" ]; then
  grep -qF 'mise activate' "$SHELL_RC" || echo 'eval "$(~/.local/bin/mise activate)"' >> "$SHELL_RC"
fi
grep -qF 'mise/shims' "${ZDOTDIR:-$HOME}/.zshenv" 2>/dev/null \
  || echo 'export PATH="$HOME/.local/share/mise/shims:$PATH"' >> "${ZDOTDIR:-$HOME}/.zshenv"

echo "==> Installing toolchains via mise..."
mise install

# Make mise-managed tools available in this shell session without requiring
# a full shell restart (shims may not be in PATH yet on first install).
export PATH="$HOME/.local/share/mise/shims:$PATH"

# mise installs bazelisk as 'bazelisk', not 'bazel'. Create a 'bazel' symlink
# next to the bazelisk binary so 'bazel' resolves everywhere in PATH.
if command -v bazelisk &>/dev/null && ! command -v bazel &>/dev/null; then
  BAZELISK_BIN="$(command -v bazelisk)"
  BAZELISK_DIR="$(dirname "$BAZELISK_BIN")"
  ln -sf "$BAZELISK_BIN" "$BAZELISK_DIR/bazel"
  echo "  Created bazel -> bazelisk symlink in $BAZELISK_DIR"
fi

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

echo "==> Pulling infrastructure images..."
docker compose -f "$(dirname "$0")/../local/docker-compose.yml" pull postgres redis nats

echo "==> Setting up SOPS age key directory..."
mkdir -p ~/.config/sops/age
SHELL_RC=""
if [ -f ~/.zshrc ]; then
  SHELL_RC=~/.zshrc
elif [ -f ~/.bashrc ]; then
  SHELL_RC=~/.bashrc
fi
if [ -n "$SHELL_RC" ]; then
  grep -qF 'SOPS_AGE_KEY_FILE' "$SHELL_RC" || echo 'export SOPS_AGE_KEY_FILE=~/.config/sops/age/keys.txt' >> "$SHELL_RC"
fi
export SOPS_AGE_KEY_FILE=~/.config/sops/age/keys.txt

echo "==> Installing pre-commit hooks..."
if command -v pre-commit &>/dev/null; then
  pre-commit install
else
  echo "  pre-commit not found — skipping (install it later and run: pre-commit install)"
fi

echo ""
echo "==> Setup complete!"
echo ""
echo "  Next steps:"
echo "    Paste your age private key into ~/.config/sops/age/keys.txt"
echo "    just doctor          # verify everything is healthy"
echo "    just deps            # start local infrastructure"
echo "    just check           # build and test everything"
