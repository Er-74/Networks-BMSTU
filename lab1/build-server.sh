#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"

arch=${1:-amd64}
case "$arch" in
    amd64|arm64) ;;
    *) printf 'Использование: %s [amd64|arm64]\n' "$0" >&2; exit 2 ;;
esac

mkdir -p bin
output="bin/lab1-server-linux-${arch}"
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$output" ./server
printf '%s\n' "$output"
