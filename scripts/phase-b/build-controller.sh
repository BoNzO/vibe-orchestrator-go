#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
out=${1:-"$root/dist/vibe-linux-arm64"}
mkdir -p "$(dirname "$out")"
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -o "$out" ./cmd/vibe
file "$out"
