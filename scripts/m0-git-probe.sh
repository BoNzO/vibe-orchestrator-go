#!/usr/bin/env bash
set -euo pipefail
d=$(mktemp -d)
trap 'rm -rf -- "$d"' EXIT
git init -q "$d/repo"
echo base > "$d/repo/file"
git -C "$d/repo" add file
git -C "$d/repo" -c user.name=Probe -c user.email=probe@example.invalid commit -qm source
base=$(git -C "$d/repo" rev-parse HEAD)
git -C "$d/repo" worktree add -q --detach "$d/run" "$base"
cat "$d/run/.git"
git -C "$d/run" rev-parse --git-common-dir
echo candidate > "$d/run/file"
git -C "$d/run" add file
tree=$(git -C "$d/run" write-tree)
cp=$(git -C "$d/run" -c user.name=Probe -c user.email=probe@example.invalid commit-tree "$tree" -p "$base" -m checkpoint)
git -C "$d/run" update-ref refs/vibe/probe/checkpoint "$cp"
echo interrupted > "$d/run/file"
git -C "$d/run" reset --hard "$cp" >/dev/null
test "$(cat "$d/run/file")" = candidate
test "$(cat "$d/repo/file")" = base
test "$(git -C "$d/repo" rev-parse HEAD)" = "$base"
test "$(git -C "$d/repo" archive "$cp" | tar -t)" = file
echo 'PASS: synthetic checkpoint restore, original unchanged, archive contains tracked file only'
echo 'NOT TESTED: isolation, interrupted edit preservation, atomic recovery'
