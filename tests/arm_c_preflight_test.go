//go:build !windows

package contract_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestArmCPreflightRejectsWrongRelayHash(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}
	script, err := filepath.Abs(filepath.Join("..", "scripts", "m5", "arm_c_preflight.py"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	goodRelay := strings.Repeat("a", 64)
	badRelay := strings.Repeat("b", 64)
	write := func(relay string) {
		t.Helper()
		for _, p := range []string{"P1", "P2", "P3", "P4", "P5"} {
			body := `{"campaign_id":"m5-measured-test","relay_hash":"` + relay + `"}`
			if err := os.WriteFile(filepath.Join(dir, p+".json"), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	run := func() (int, string) {
		t.Helper()
		code := `import importlib.util, sys
spec = importlib.util.spec_from_file_location("arm", sys.argv[1])
m = importlib.util.module_from_spec(spec); spec.loader.exec_module(m)
errs = m.validate_configs(sys.argv[2], sys.argv[3], "m5-measured-test")
print(";".join(errs))
raise SystemExit(1 if errs else 0)`
		cmd := exec.Command(python, "-c", code, script, dir, goodRelay)
		cmd.Env = append(cmd.Environ(), "PYTHONDONTWRITEBYTECODE=1")
		out, err := cmd.CombinedOutput()
		codeExit := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				codeExit = ee.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		return codeExit, string(out)
	}
	write(goodRelay)
	if code, out := run(); code != 0 {
		t.Fatalf("valid configs rejected: code=%d out=%s", code, out)
	}
	write(badRelay)
	code, out := run()
	if code == 0 || !strings.Contains(out, "relay_hash") {
		t.Fatalf("wrong relay hash not rejected: code=%d out=%s", code, out)
	}
}
