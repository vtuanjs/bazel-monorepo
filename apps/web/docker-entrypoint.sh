#!/bin/sh
set -e

# Replace __NEXT_PUBLIC_*__ placeholders baked at build time with runtime env values.
# The app lives inside the js_binary runfiles tree under /app, so we search broadly.
# Use @ as sed delimiter so URLs with slashes don't break the substitution.
printenv | grep '^NEXT_PUBLIC_' | while IFS='=' read -r key value; do
    find /app -path "*/.next/static*" -name "*.js" -type f \
        -exec sed -i "s@__${key}__@${value}@g" {} +
done

# Execute the standalone server via the js_binary wrapper at /app/server.
# The wrapper sets up NODE_PATH and the runfiles tree before starting node.
exec /app/server "$@"
