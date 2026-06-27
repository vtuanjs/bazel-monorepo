#!/bin/sh
set -e

RUNFILES="/app/apps/iam-web/server.runfiles"
STANDALONE="$RUNFILES/_main/apps/iam-web/server/standalone"

# Fix 1: The js_binary launcher embeds the *build-host* Node.js in its runfiles.
# When the build host differs from the container (e.g. images built on macOS, or
# a CI host of another arch), that binary can't execute here. Repoint any embedded
# node that fails to run at the base image's node. No-ops on a matching native build.
for n in $(find "$RUNFILES" -path "*/nodejs/bin/node" 2>/dev/null); do
    if ! "$n" --version >/dev/null 2>&1; then
        ln -sf "$(command -v node)" "$n"
    fi
done

# Fix 2: The js_binary launcher expects server.js at standalone/apps/iam-web/server.js,
# but Bazel emits it under a config-specific bazel-out path. Symlink it into place.
REAL_SERVER=$(find "$STANDALONE/bazel-out" -name server.js -path "*/apps/iam-web/server.js" 2>/dev/null | head -1)
if [ -z "$REAL_SERVER" ]; then
    echo "ERROR: could not find Next.js standalone server.js" >&2
    exit 1
fi
REAL_DIR=$(dirname "$REAL_SERVER")
APPS_DIR="$STANDALONE/apps/iam-web"

if [ ! -f "$APPS_DIR/server.js" ]; then
    ln -sf "$REAL_SERVER" "$APPS_DIR/server.js"
fi

# Fix 3: The .next directory is split across two locations:
#   bazel-out path: BUILD_ID, server manifests, server/  (used when __dirname = real path)
#   apps/iam-web:   .next/static only                    (used when __dirname = symlink dir)
# Whichever path Node resolves as __dirname, both .next dirs need to be complete.
REAL_NEXT="$REAL_DIR/.next"
APPS_NEXT="$APPS_DIR/.next"

for item in BUILD_ID app-build-manifest.json app-path-routes-manifest.json build-manifest.json package.json prerender-manifest.json react-loadable-manifest.json required-server-files.json routes-manifest.json server; do
    if [ ! -e "$APPS_NEXT/$item" ] && [ -e "$REAL_NEXT/$item" ]; then
        ln -sf "$REAL_NEXT/$item" "$APPS_NEXT/$item"
    fi
done

if [ ! -e "$REAL_NEXT/static" ] && [ -d "$APPS_NEXT/static" ]; then
    ln -sf "$APPS_NEXT/static" "$REAL_NEXT/static"
fi

if [ ! -e "$REAL_DIR/public" ] && [ -d "$APPS_DIR/public" ]; then
    ln -sf "$APPS_DIR/public" "$REAL_DIR/public"
fi

# Replace __NEXT_PUBLIC_*__ placeholders baked at build time with runtime env values.
# Use @ as sed delimiter so URLs with slashes don't break the substitution.
printenv | grep '^NEXT_PUBLIC_' | while IFS='=' read -r key value; do
    find "$APPS_NEXT/static" -name "*.js" -type f \
        -exec sed -i "s@__${key}__@${value}@g" {} +
done

exec /app/apps/iam-web/server "$@"
