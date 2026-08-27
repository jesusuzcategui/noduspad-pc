#!/usr/bin/env bash
# Runs `go` inside a podman container with this directory mounted, so no
# local Go install is needed. Usage: ./go-docker.sh test ./...
set -euo pipefail
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec podman run --rm \
  -v "$DIR":/workspace:Z \
  -w /workspace \
  -e GOCACHE=/workspace/.gocache \
  -e GOPATH=/workspace/.gopath \
  docker.io/library/golang:1.23 \
  go "$@"
