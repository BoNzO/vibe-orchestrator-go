#!/bin/sh
set -eu
: "${VIBE_DEVELOPER_IMAGE_ID:?set pinned developer image sha256}"
: "${VIBE_VERIFIER_IMAGE_ID:?set pinned verifier image sha256}"
for id in "$VIBE_DEVELOPER_IMAGE_ID" "$VIBE_VERIFIER_IMAGE_ID"; do
  case "$id" in sha256:*) ;; *) echo "unpinned image: $id" >&2; exit 1;; esac
  [ "${#id}" -eq 71 ] || { echo "invalid digest length: $id" >&2; exit 1; }
  podman image inspect --format '{{.Id}}' "$id" | grep -qx "${id#sha256:}" || { echo "image missing: $id" >&2; exit 1; }
done
