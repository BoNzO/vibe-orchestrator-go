//go:build !windows

package contract_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestR14ContinuationVMNamesFitPodmanLimit(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "run-measured-r14-continue.py"))
	if err != nil {
		t.Fatal(err)
	}
	code := `import importlib.util, sys
sys.path.insert(0, "scripts/m5")
spec = importlib.util.spec_from_file_location("r14c", sys.argv[1])
m = importlib.util.module_from_spec(spec); spec.loader.exec_module(m)
names=[m.vm_name(i) for i in range(1,46)]
assert len(set(names))==45, names
assert all(len(n)<=30 for n in names), names
print("ok")`
	cmd := exec.Command(python, "-c", code, script)
	cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("vm name check failed: %v\n%s", err, out)
	}
	if strings.TrimSpace(string(out)) != "ok" {
		t.Fatalf("unexpected output: %s", out)
	}
}
