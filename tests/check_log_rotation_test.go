//go:build !windows

package contract_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckLogRotation(t *testing.T) {
	root := t.TempDir()
	script, err := os.ReadFile("../scripts/check")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(script), "scripts/rotate_check_logs.py") {
		t.Fatal("gate does not rotate completed logs")
	}
	// Run the production rotator only in an isolated temporary directory.
	cmd := exec.Command("python3", "-E", "-B", "-c", `
from pathlib import Path
import sys, os, subprocess
base=Path(sys.argv[1])
helper=sys.argv[2]
def log(name):
    p=base/name
    p.mkdir(mode=0o700)
    (p/"cover.out").write_text("coverage")
    return p
active=log("vibe-check.active0000")
legacy=log("vibe-check.1234")
foreign=log("evidence")
for p in (legacy,foreign):
    (p/".vibe-complete").touch()
linked=base/"vibe-check.linked0000"
linked.symlink_to(foreign, target_is_directory=True)
unsafe=log("vibe-check.unsafe0000")
(unsafe/".vibe-complete").touch()
(unsafe/"test.log").symlink_to(foreign/"cover.out")
extra=log("vibe-check.extra00000")
(extra/".vibe-complete").touch()
(extra/"manifest.json").touch()
completed=[]
for n in range(8):
    p=log(f"vibe-check.{n:010d}")
    subprocess.run([sys.executable,"-B",helper,str(p)],check=True)
    os.utime(p/".vibe-complete",(100+n,100+n))
    completed.append(p)
assert [p.exists() for p in completed]==[False]*3+[True]*5
for p in (active,legacy,foreign,unsafe,extra,linked):
    assert (p/"cover.out").read_text()=="coverage"
assert linked.is_symlink() and (unsafe/"test.log").is_symlink()
assert (extra/"manifest.json").exists()
`, root, filepath.Join("..", "scripts", "rotate_check_logs.py"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
