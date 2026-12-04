#!/usr/bin/env bash
#MISE description="Build bin/sonk with version info"
set -euo pipefail

VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
COMMIT="$(git rev-parse --verify --quiet HEAD 2>/dev/null || echo unknown)"

go build \
  -ldflags "-X github.com/bkenks/sonk/cmd.version=$VERSION -X github.com/bkenks/sonk/cmd.commit=$COMMIT" \
  -o bin/sonk .
