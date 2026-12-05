#!/bin/sh
# Build the guest controller for the Linux ARM64 experimental VM.
# The phase-B controller is cmd/vibe-phaseb, never cmd/vibe.
set -eu
root=$(CDPATH='' cd -- "$(dirname "$0")/../.." && pwd)
out=${1:-"$root/dist/vibe-phaseb-linux-arm64"}
mkdir -p "$(dirname "$out")"
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -o "$out" ./cmd/vibe-phaseb
file "$out"
