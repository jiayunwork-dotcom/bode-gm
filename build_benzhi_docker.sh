#!/usr/bin/env bash
# Build the benzhi (local-only) precompiled image for this module.
set -euo pipefail

IMAGE="${1:-bode-gm-benzhi}"
PLATFORM="${2:-linux/amd64}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "building $IMAGE for $PLATFORM using benzhi.Dockerfile"
docker build \
  --platform "$PLATFORM" \
  -f "$SCRIPT_DIR/benzhi.Dockerfile" \
  -t "$IMAGE" \
  "$SCRIPT_DIR"

echo "done: $IMAGE"
