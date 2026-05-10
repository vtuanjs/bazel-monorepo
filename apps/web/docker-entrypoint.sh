#!/bin/sh
set -e

# Locate server.js — it lives at a platform-specific depth inside /app
# because Bazel's output path (bazel-out/<config>/bin/apps/web/) is embedded
# by Next.js standalone into the directory structure.
SERVER=$(find /app -name "server.js" ! -path "*/node_modules/*" 2>/dev/null | head -1)
if [ -z "$SERVER" ]; then
    echo "ERROR: server.js not found under /app" >&2
    exit 1
fi
SERVERDIR=$(dirname "$SERVER")

# Replace __NEXT_PUBLIC_*__ placeholders baked at build time with runtime env values.
# Use @ as sed delimiter so URLs with slashes don't break the substitution.
printenv | grep '^NEXT_PUBLIC_' | while IFS='=' read -r key value; do
    find "$SERVERDIR/.next" -type f -name "*.js" \
        -exec sed -i "s@__${key}__@${value}@g" {} +
done

cd "$SERVERDIR"
exec node server.js
