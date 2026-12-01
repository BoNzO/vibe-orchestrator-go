package podmanruntime

import "testing"

// drainedCapsEqual pins the exact daemon expansion of --cap-drop=ALL as
// observed live on libkrun Podman: the wildcard must never reach inspect.
func TestSandboxCapsDrainExactlyInternal(t *testing.T) {
	// diffCaps is the diagnostic twin of drainedCapsEqual: the pinned set
	// gives no missing and no extra; duplicates surface as extras.
	if missing, extra := diffCaps([]string{"CAP_CHOWN", "CAP_DAC_override"}); len(missing) == 0 && len(extra) == 0 {
		t.Fatal("diffCaps accepted garbage")
	}
	t.Parallel()
	live := []string{"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER", "CAP_FSETID", "CAP_KILL", "CAP_NET_BIND_SERVICE", "CAP_SETFCAP", "CAP_SETGID", "CAP_SETPCAP", "CAP_SETUID", "CAP_SYS_CHROOT"}
	if !drainedCapsEqual(live) {
		t.Fatal("live post-drain set rejected")
	}
	for _, bad := range [][]string{nil, {}, {"ALL"}, {"CAP_CHOWN"}, append(append([]string(nil), live...), "CAP_SYS_ADMIN"), append(append([]string(nil), live...), live[0])} {
		if drainedCapsEqual(bad) {
			t.Fatalf("drainedCapsEqual accepted %v", bad)
		}
	}
	rev := append([]string(nil), live...)
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	if !drainedCapsEqual(rev) {
		t.Fatal("order must not matter")
	}
}
