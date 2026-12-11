package phaseb

import "testing"

func TestBoolIntAndHostActionCount(t *testing.T) {
	if boolInt(true) != 1 || boolInt(false) != 0 {
		t.Fatal("boolInt")
	}
	if hostActionCount(hostArgs{plan: true}) != 1 || hostActionCount(hostArgs{plan: true, run: true}) != 2 {
		t.Fatal("hostActionCount")
	}
}
