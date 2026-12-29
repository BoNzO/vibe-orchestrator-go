//go:build !windows

package contract_test

import (
	"os/exec"
	"testing"
)

func TestP5StockBalanceRunGate(t *testing.T) {
	cmd := exec.Command("python3", "-E", "-B", "-c", `
import hashlib
from pathlib import Path
import render_t20_diagnostic_configs as renderer
import run_t20_diagnostic as runner
target,digest=runner.PUBLIC_CHECKS["P5"]
assert target=="cmd/api/m5_public_test.go"
source=Path("../../tests/benchmark/m5/public/p5/m5_public_test.go.txt")
assert hashlib.sha256(source.read_bytes()).hexdigest()==digest
check={"id":"p5-go-test","scope":"run","mandatory":True}
cfg={"policy":{"checks":[check]},"message":"P5"}
entry={}
for _ in range(2):
    renderer.bind_p5_check(cfg,entry)
assert cfg["policy"]["protected_paths"]==cfg["policy"]["run_only_protected_paths"]==[target]
assert entry["public_test_sha256"]==digest and entry["public_test_path"]==target
assert cfg["message"].count("GET /api/v1/stocks/{id}")==1
assert cfg["message"].count("DELETE /api/v1/stocks/{id}/reservations/{reservation_id}")==1
for key,value in (("scope","task"),("mandatory",False),("id","p5-task-test")):
    cfg["policy"]["checks"]=[dict(check,**{key:value})]
    try: renderer.bind_p5_check(cfg,entry)
    except RuntimeError: continue
    raise AssertionError(key)
`)
	cmd.Dir = "../scripts/m5"
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
