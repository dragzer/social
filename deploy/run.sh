#!/usr/bin/env bash
# Assemble the social plugin with the dragzer/system host and run the local
# stack from dragzer/build's deploy scripts:
#   1. clone (or reuse) the dragzer/system and dragzer/build checkouts
#   2. build the dzb CLI from the build checkout
#   3. assemble a staging workspace (host + this plugin) with dzb
#   4. start the stack with dragzer/build deploy/scripts/deploy.sh
#
# Usage:
#   bash deploy/run.sh [deploy.sh args...]
#
# Environment:
#   DRAGZ_WORK_DIR     scratch directory (default: <plugin repo>/.dragz-work)
#   DRAGZ_SYSTEM_REPO  host git URL (default: https://github.com/dragzer/system.git)
#   DRAGZ_SYSTEM_REF   host git ref (default: main)
#   DRAGZ_BUILD_REPO   build git URL (default: https://github.com/dragzer/build.git)
#   DRAGZ_BUILD_REF    build git ref (default: v0.1.5)
set -Eeuo pipefail

PLUGIN_ID="social"
PLUGIN_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WORK_DIR="${DRAGZ_WORK_DIR:-$PLUGIN_ROOT/.dragz-work}"
SYSTEM_DIR="$WORK_DIR/system"
BUILD_DIR="$WORK_DIR/build"
STAGING_DIR="$WORK_DIR/staging"
BUILD_BIN="$WORK_DIR/dzb"
SYSTEM_REPO="${DRAGZ_SYSTEM_REPO:-https://github.com/dragzer/system.git}"
SYSTEM_REF="${DRAGZ_SYSTEM_REF:-main}"
BUILD_REPO="${DRAGZ_BUILD_REPO:-https://github.com/dragzer/build.git}"
BUILD_REF="${DRAGZ_BUILD_REF:-v0.1.5}"

checkout() {
  local dir="$1" repo="$2" ref="$3"
  if [ ! -d "$dir/.git" ]; then
    echo "==> cloning $repo ($ref) into $dir"
    mkdir -p "$(dirname "$dir")"
    git clone --depth 1 --branch "$ref" "$repo" "$dir"
  else
    echo "==> reusing checkout at $dir ($ref)"
    git -C "$dir" fetch --depth 1 origin "$ref"
    git -C "$dir" checkout --detach FETCH_HEAD
  fi
}

checkout "$SYSTEM_DIR" "$SYSTEM_REPO" "$SYSTEM_REF"
checkout "$BUILD_DIR" "$BUILD_REPO" "$BUILD_REF"

echo "==> building dzb CLI"
(cd "$BUILD_DIR" && go build -o "$BUILD_BIN" ./cmd/dzb)

echo "==> assembling $PLUGIN_ID into staging workspace"
rm -rf "$STAGING_DIR"
"$BUILD_BIN" assemble \
  -workspace "$STAGING_DIR" \
  -system "$SYSTEM_DIR" -system-ref "$SYSTEM_REF" \
  -dir "$PLUGIN_ROOT" -force

echo "==> starting stack"
export WORKSPACE_DIR="$STAGING_DIR"
export DRAGZ_BUNDLE_DIR="$BUILD_DIR"
exec bash "$BUILD_DIR/deploy/scripts/deploy.sh" "$@"
