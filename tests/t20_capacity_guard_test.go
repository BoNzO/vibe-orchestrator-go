//go:build !windows

package contract_test

import (
	"os/exec"
	"testing"
)

func TestT20PreflightReservesSlotAndVM(t *testing.T) {
	cmd := exec.Command("python3", "-E", "-B", "-c", `
import t20_capacity as c
g = 1 << 30
assert c.policy_snapshot()["preflight_min_free_bytes"] == 30*g
for free in (15658385408, 24*g, 30*g-1, 30*g, 30*g+1):
    if c.check_preflight(".", free) != (free >= 30*g, free):
        raise AssertionError(free)
    errors, _, _ = c.check_slot(".", free=free, retained=0)
    assert bool(errors) == (free < 16*g)
assert c.check_slot(".", free=16*g, retained=0)[0] == []
assert c.check_slot(".", free=16*g-1, retained=0)[0]
assert c.check_slot(".", retained_path=".", free=30*g, retained=10*g+1)[0]
assert c.OFFLINE_MIN_FREE_BYTES == 2*g
`)
	cmd.Dir = "../scripts/m5"
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
