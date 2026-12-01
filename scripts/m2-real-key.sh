#!/bin/bash
# Owner-only credential launcher for the M2 real-provider test.
#
# Reads the OpenCode Go API key from the terminal without echoing, writes it to
# a 0600 file, and prints only that path. The key never appears in argv, the
# environment, or the shell history of this invocation. It cannot promise that
# no other process or copy exists; run it in a trusted terminal.
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "usage: $0 <private-directory>" >&2
  exit 2
fi
dest="$1"
umask 077
mkdir -p "$dest"
path="$dest/provider.key"
if [ -e "$path" ]; then
  echo "refusing to overwrite an existing credential: $path" >&2
  exit 3
fi

printf 'OpenCode Go API key: ' >&2
IFS= read -r -s key || true
printf '\n' >&2
if [ -z "${key:-}" ]; then
  echo "empty credential" >&2
  exit 1
fi
printf '%s' "$key" > "$path"
chmod 600 "$path"
unset key
printf '%s\n' "$path"
