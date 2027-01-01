#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
canon() { python3 -c 'import os,sys; print(os.path.realpath(sys.argv[1]))' "$1"; }
provider_key=$(canon "${M5_PROVIDER_KEY_FILE:?set M5_PROVIDER_KEY_FILE to a private owner-only key file}")
p1_source=$(canon "${M5_P1_SOURCE:?set M5_P1_SOURCE to a clean P1 checkout at the pinned baseline}")
phaseb_config=$(canon "${M5_PHASEB_CONFIG:?set M5_PHASEB_CONFIG to the prepared real-provider Phase B config}")
protected_dir=$(canon "${M5_PROTECTED_DIR:?set M5_PROTECTED_DIR to the private evaluator directory}")
work_root=$(canon "${M5_DRY_RUN_ROOT:?set M5_DRY_RUN_ROOT to a new private dry-run directory}")
campaign_id=${M5_DRY_RUN_CAMPAIGN:-m5-dryrun}
protocol=${M5_PROTOCOL_SHA256:-0c1a337b8c373a6b02aa92e700854435c6c59a1792c39362f761815380169fcd}

[ -f "$provider_key" ] || { echo "missing provider key file" >&2; exit 1; }
[ -d "$p1_source/.git" ] || { echo "missing P1 source checkout" >&2; exit 1; }
[ -f "$phaseb_config" ] || { echo "missing Phase B config" >&2; exit 1; }
[ -d "$protected_dir" ] || { echo "missing protected evaluator directory" >&2; exit 1; }

mkdir -p "$work_root"
chmod 700 "$work_root"
work_root=$(CDPATH= cd -- "$work_root" && pwd)
for d in control records proofs stages stages/.outputs protected; do mkdir -p "$work_root/$d"; chmod 700 "$work_root/$d"; done
opencode_bin=$(command -v opencode)
sandbox_bin=$(command -v sandbox-exec)
[ -x "$opencode_bin" ] || { echo "missing opencode binary" >&2; exit 1; }
[ -x "$sandbox_bin" ] || { echo "missing sandbox-exec" >&2; exit 1; }
vibe="$work_root/vibe"
(cd "$root" && GOTOOLCHAIN=go1.27.5 go build -o "$vibe" ./cmd/vibe)

order="$work_root/order.csv"
cat >"$order" <<'CSV'
slot,block,project,repetition,position,arm,block_order
1,P1-R1,P1,1,1,A,ABC
2,P1-R1,P1,1,2,B,ABC
3,P1-R1,P1,1,3,C,ABC
CSV

prepare_workspace() {
  dest=$1
  rm -rf "$dest"
  git clone -q --no-hardlinks "$p1_source" "$dest"
  git -C "$dest" checkout -q 361889026b2c39504cce1982bcc084b49ceba161
  test "$(git -C "$dest" rev-parse --short HEAD)" = "3618890"
}
prepare_workspace "$work_root/arm-a"
prepare_workspace "$work_root/arm-b"
mkdir -p "$work_root/arm-b/scripts/m5"
cp "$root/scripts/m5/arm-b-visible-check.sh" "$work_root/arm-b/scripts/m5/arm-b-visible-check.sh"
chmod 755 "$work_root/arm-b/scripts/m5/arm-b-visible-check.sh"

tmp_home="$work_root/arm-home"
mkdir -p "$tmp_home"
chmod 700 "$tmp_home"
sandbox_profile() {
  ws=$1
  sed -e "s#__PROTECTED__#$protected_dir#g" \
      -e "s#__KEYFILE__#$provider_key#g" \
      -e "s#__WORKSPACE__#$ws#g" \
      -e "s#__TMP__#$work_root/arm-home#g" \
      "$root/scripts/m5/host-sandbox.sb"
}

"$vibe" m5 init --db "$work_root/state.db" --campaign "$campaign_id" \
  --protocol "$protocol" --run-order "$order" \
  --global-cap 10.70 --run-cap 3.21 --timeout 1h
if [ -x "$work_root/bin/m5-init-authority" ]; then
  "$work_root/bin/m5-init-authority" "$phaseb_config" "$work_root/state.db"
fi

run_ab() {
  arm=$1
  slot=$2
  run_id=$3
  ws=$4
  profile=$work_root/sandbox-$arm.sb
  sandbox_profile "$ws" >"$profile"
  prompt="Implement this P1 requirement in the current Reconify repository: add the CLI option reconcile --fail-on-duplicates. A duplicate is defined by the source's configured duplicate grouping key. In strict mode scan both inputs under the chosen source configuration, detect duplicate grouping keys, return the diagnostic code DUPLICATE_INPUT with source, grouping key and affected row count without dumping row contents, and do not publish a reconciliation result. On duplicate-free input strict mode must give the same reconciliation as the ordinary command. Preserve the existing default duplicate annotation and matching behavior, all output formats, and never overwrite an existing output on error. Make the minimal required code and test changes; do not modify docs or skills; run targeted tests; once the tests pass, stop immediately and report completion."
  env HOME="$work_root/arm-home" XDG_CONFIG_HOME="$work_root/arm-home/config" \
      XDG_CACHE_HOME="$work_root/arm-home/cache" XDG_DATA_HOME="$work_root/arm-home/data" \
      XDG_STATE_HOME="$work_root/arm-home/state" TMPDIR="$work_root/arm-home" \
      "$vibe" m5 run --db "$work_root/state.db" --campaign "$campaign_id" \
      --slot "$slot" --run-id "$run_id" --arm "$arm" \
      --provider-key-file "$provider_key" --workspace "$ws" \
      -- "$sandbox_bin" -f "$profile" \
      "$opencode_bin" run --pure --format json \
      --dir "$ws" --title "M5 dry-run $arm $run_id" \
      --model vibe-gateway/deepseek-v4.1-flash --agent build "$prompt"
}
run_ab A 1 dry-a "$work_root/arm-a"
run_ab B 2 dry-b "$work_root/arm-b"
cp "$work_root/state.db" "$work_root/state.ab.bak"

"$vibe" m5 run --db "$work_root/state.db" --campaign "$campaign_id" \
  --slot 3 --run-id dry-c --arm C --phaseb-config "$phaseb_config"

"$vibe" m5 report --db "$work_root/state.db" --campaign "$campaign_id" \
  --out "$work_root/report.md"
echo "dry-run complete: $work_root/report.md"
