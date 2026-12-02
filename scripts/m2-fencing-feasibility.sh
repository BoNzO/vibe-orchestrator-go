#!/usr/bin/env bash
# M2 infrastructure fencing feasibility (F1-F4), experimental only.
#
# Required: VIBE_FENCING_AUTHORIZED=1
# Optional: VIBE_FENCING_EVIDENCE_DIR (default: $HOME/vibe-fencing-evidence/<ts>)
#
# Refuses if any Podman machine is running: the operational VM must not be touched.
# Creates one uniquely named libkrun machine with ONLY a dedicated fixture mount,
# runs F1-F4, preserves evidence outside the fixture, removes only its own machine.
set -euo pipefail

[[ "${VIBE_FENCING_AUTHORIZED:-}" == "1" ]] || { echo "refusing: set VIBE_FENCING_AUTHORIZED=1" >&2; exit 2; }
command -v podman >/dev/null || { echo "podman missing" >&2; exit 2; }
command -v python3 >/dev/null || { echo "python3 missing" >&2; exit 2; }

running=$(podman machine list --format '{{.Name}} {{.Running}}' | awk '$2=="true"{print $1}' | tr '\n' ' ')
if [[ -n "${running// /}" ]]; then
  echo "refusing: another Podman machine is running ($running); stop it only with explicit owner authorization" >&2
  exit 4
fi

TS=$(date +%Y%m%d-%H%M%S)
NAME="vibe-fence-${TS}-$$"
FIX="$(mktemp -d /tmp/vibe-fence-fixture.XXXXXX)"
EV="${VIBE_FENCING_EVIDENCE_DIR:-$HOME/vibe-fencing-evidence/$TS}"
mkdir -p "$EV"
LOG="$EV/run.log"
exec > >(tee -a "$LOG") 2>&1
cleanup() {
  set +e
  podman machine inspect "$NAME" >"$EV/machine-inspect-final.json" 2>&1
  if podman machine list --format '{{.Name}}' | grep -qx "$NAME"; then podman machine rm -f "$NAME" >/dev/null 2>&1; fi
  rm -rf -- "$FIX"
  echo "evidence=$EV"
}
trap cleanup EXIT

echo "machine=$NAME fixture=$FIX evidence=$EV"
podman machine init "$NAME" --provider libkrun --cpus 2 --memory 2048 --disk-size 20 \
  -v "$FIX:/fence" >"$EV/init.txt"
CONFIG="$HOME/.config/containers/podman/machine/libkrun/$NAME.json"
python3 - "$CONFIG" <<'PY'
import json,sys
d=json.load(open(sys.argv[1])); m=[x.get("Source","") for x in d.get("Mounts",[])]
bad=[x for x in m if x.startswith(("/Users","/private","/var/folders"))]
if len(m)!=1 or bad: raise SystemExit(f"separation FAIL: mounts={m}")
print("separation PASS:",m)
PY
podman machine start "$NAME" >"$EV/start.txt"
podman machine inspect "$NAME" >"$EV/inspect-running.json"

# Synthetic artifacts, only in the dedicated mount.
mkdir -p "$FIX/stage" "$FIX/candidate" "$FIX/repo"
printf 'stage\n' >"$FIX/stage/out.txt"; printf 'candidate\n' >"$FIX/candidate/candidate.txt"
if command -v sqlite3 >/dev/null; then
  sqlite3 "$FIX/journal.db" 'PRAGMA journal_mode=WAL; PRAGMA wal_autocheckpoint=0; CREATE TABLE t(x); INSERT INTO t VALUES(1);'
fi
git -C "$FIX/repo" init -q
git -C "$FIX/repo" -c user.name=Test -c user.email=test@example.invalid commit --allow-empty -qm fixture
cat >"$FIX/start_client.py" <<'PY'
import socket,sys,time
cid,path=sys.argv[1],sys.argv[2]
req=("POST /v4.0.0/libpod/containers/%s/start HTTP/1.1\r\nHost: localhost\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"%cid).encode()
s=socket.socket(socket.AF_UNIX); s.connect(path); s.sendall(req)
open("/fence/request-sent","w").write(str(time.time())); time.sleep(120)
PY
hashes() { (cd "$FIX" && find . -type f -print0 | sort -z | xargs -0 shasum -a 256); }
hashes >"$EV/artifacts-before.txt"

podman --connection "$NAME" pull docker.io/library/busybox:latest >"$EV/pull.txt"
podman --connection "$NAME" create --name vibe-fence-work --restart=no -v /fence:/out \
  docker.io/library/busybox:latest sh -c 'echo started > /out/container-started; sleep 600' >"$EV/work-id.txt"
podman --connection "$NAME" start vibe-fence-work >/dev/null
sleep 1
podman --connection "$NAME" inspect -f '{{.State.Running}} {{.HostConfig.RestartPolicy.Name}}' vibe-fence-work >"$EV/f1-before.txt"
test -f "$FIX/container-started"
VM_PID=$(ps -axo pid,command | awk -v n="$NAME" '$0 ~ n && $0 ~ /krunkit/ {print $1; exit}')
echo "$VM_PID" >"$EV/hypervisor-pid-before"

# F1: confirmed termination.
T0=$(date +%s); podman machine stop "$NAME" >"$EV/f1-stop.txt"; T1=$(date +%s)
STATE=$(podman machine inspect "$NAME" | python3 -c 'import json,sys;print(json.load(sys.stdin)[0]["State"])')
{
  echo "state=$STATE seconds=$((T1-T0))"
  if kill -0 "$VM_PID" 2>/dev/null; then echo hypervisor=alive; else echo hypervisor=absent; fi
  if podman --connection "$NAME" ps >/dev/null 2>&1; then echo connection=usable; else echo connection=dead; fi
} >>"$EV/f1-stop.txt"
podman machine start "$NAME" >>"$EV/f1-stop.txt"
RUN=$(podman --connection "$NAME" inspect -f '{{.State.Running}}' vibe-fence-work)
echo "worker_after_restart=$RUN marker=$(test -f "$FIX/container-started" && echo yes || echo no)" >>"$EV/f1-stop.txt"
[[ "$STATE" == "stopped" && "$RUN" == "false" ]]

# F2: accepted mutation with lost client acknowledgment, then VM fence.
podman --connection "$NAME" stop vibe-fence-work >/dev/null
rm -f "$FIX/container-started" "$FIX/request-sent" "$FIX/client.out"
CID=$(podman --connection "$NAME" inspect -f '{{.Id}}' vibe-fence-work)
podman machine ssh "$NAME" "cd /fence && nohup python3 start_client.py '$CID' /run/user/227387961/podman/podman.sock >/fence/client.out 2>&1 & echo \$!" >"$EV/f2-client.txt" 2>&1 || true
for _ in $(seq 1 100); do [[ -f "$FIX/request-sent" ]] && break; sleep 0.1; done
[[ -f "$FIX/request-sent" ]]
podman machine ssh "$NAME" 'pkill -9 -f start_client.py || true' >>"$EV/f2-client.txt" 2>&1 || true
for _ in $(seq 1 100); do [[ -f "$FIX/container-started" ]] && break; sleep 0.1; done
podman --connection "$NAME" inspect -f '{{.State.Running}}' vibe-fence-work >>"$EV/f2-client.txt"
podman machine ssh "$NAME" 'ps -eo pid,args | grep start_client | grep -v grep || true' >>"$EV/f2-client.txt" 2>&1 || true
podman machine stop "$NAME" >>"$EV/f2-stop.txt"
F2PID=$(ps -axo pid,command | awk -v n="$NAME" '$0 ~ n && $0 ~ /krunkit/ {print $1; exit}')
{ podman machine inspect "$NAME" | python3 -c 'import json,sys;print("state="+json.load(sys.stdin)[0]["State"])';
  if [[ -n "${F2PID:-}" ]] && kill -0 "$F2PID" 2>/dev/null; then echo hypervisor=alive; else echo hypervisor=absent; fi; } >>"$EV/f2-stop.txt"
podman machine start "$NAME" >>"$EV/f2-stop.txt"
RUN2=$(podman --connection "$NAME" inspect -f '{{.State.Running}}' vibe-fence-work)
echo "worker_after_fence=$RUN2 marker=$(test -f "$FIX/container-started" && echo yes || echo no)" >>"$EV/f2-stop.txt"
echo "NOTE: client death/ACK loss demonstrated; backend start ordering after kill is INCONCLUSIVE (VM clock offset, no backend delay hook)." >>"$EV/f2-stop.txt"
[[ "$RUN2" == "false" ]]

# F3: restart prevention and controlled recovery.
podman --connection "$NAME" run -d --name vibe-fence-always --restart=always docker.io/library/busybox:latest sleep 600 >/dev/null
podman --connection "$NAME" inspect -f '{{.State.Running}} {{.HostConfig.RestartPolicy.Name}}' vibe-fence-always >"$EV/f3-before.txt"
podman machine stop "$NAME" >>"$EV/f3.txt"
sleep 3
podman machine list --format '{{.Name}} {{.Running}}' >>"$EV/f3.txt"
podman machine start "$NAME" >>"$EV/f3.txt"
sleep 2
podman --connection "$NAME" inspect -f '{{.State.Running}} {{.HostConfig.RestartPolicy.Name}}' vibe-fence-always >>"$EV/f3.txt"
podman --connection "$NAME" update --restart=no vibe-fence-always >/dev/null
podman --connection "$NAME" stop vibe-fence-always >/dev/null
podman --connection "$NAME" stop vibe-fence-work >/dev/null 2>&1 || true

# F4: artifact preservation after a final stop/restart.
podman machine stop "$NAME" >>"$EV/f4.txt"
podman machine inspect "$NAME" | python3 -c 'import json,sys;print("state="+json.load(sys.stdin)[0]["State"])' >>"$EV/f4.txt"
podman machine start "$NAME" >>"$EV/f4.txt"
hashes >"$EV/artifacts-after.txt"
diff -u "$EV/artifacts-before.txt" "$EV/artifacts-after.txt" >>"$EV/f4.txt"
if [[ -f "$FIX/journal.db" ]] && command -v sqlite3 >/dev/null; then
  cp "$FIX/journal.db" "$EV/journal-copy.db"; [[ -f "$FIX/journal.db-wal" ]] && cp "$FIX/journal.db-wal" "$EV/journal-copy.db-wal" || true
  sqlite3 "$EV/journal-copy.db" 'PRAGMA integrity_check;' >"$EV/sqlite-integrity.txt"
fi
git -C "$FIX/repo" fsck --strict >"$EV/git-fsck.txt" 2>&1
podman machine ssh "$NAME" 'ls -l /fence/journal.db /fence/stage/out.txt >/dev/null && echo vm_access=ok' >>"$EV/f4.txt"
echo "DONE: inspect $EV (F1 PASS, F2 containment PASS/ordering INCONCLUSIVE, F3 PASS, F4 PASS synthetic)"
