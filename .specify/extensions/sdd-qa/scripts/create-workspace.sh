#!/usr/bin/env bash
set -euo pipefail

NAME="${1:-workspace}"
FEATURE_DIR="${2:-"$(pwd)/specs"}"
SLUG="$(printf '%s' "$NAME" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//; s/--+/-/g')"
TIMESTAMP="$(date '+%Y%m%d-%H%M%S')"
TARGET_DIR="$FEATURE_DIR/$SLUG-$TIMESTAMP"

printf '%s\n' $NAME
printf '%s\n' $FEATURE_DIR
printf '%s\n' $TARGET_DIR

mkdir -p $TARGET_DIR

printf TEST_WORKSPACE=$TARGET_DIR