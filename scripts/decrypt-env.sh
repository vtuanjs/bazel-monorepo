#!/usr/bin/env bash
# Usage: decrypt-env.sh <app>
# Decrypts apps/<app>/.env.enc (dotenv, optionally SOPS-encrypted) → apps/<app>/.env
set -euo pipefail

APP="${1:?APP name required. Usage: decrypt-env.sh <app>}"
SRC="apps/$APP/.env.enc"
DEST="apps/$APP/.env"

[[ -f "$SRC" ]] || { echo "Error: $SRC not found"; exit 1; }

if grep -q 'sops_version=' "$SRC"; then
    sops --decrypt --input-type dotenv --output-type dotenv "$SRC" > "$DEST"
else
    cp "$SRC" "$DEST"
fi
echo "Generated $DEST"
