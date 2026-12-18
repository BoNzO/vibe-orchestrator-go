package configsnapshot

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func baseConfig() Config {
	return Config{Policy: "pol-a", TaskPlan: "plan-v1", AgentProfiles: map[string]string{"developer": "profile-d"},
		ProviderTarget: "opencode-go/fixed", SandboxImage: "img@sha256:abc", Runtime: "podman-rootless",
		Verification: "verify-v1", ContextRules: "ctx-v1", BudgetRules: "budget-v1",
		OwnerHardLimits: map[string]string{"max_cost_usd": "1.00"}, CredentialRefs: []string{"PROVIDER_KEY"},
		SecurityPolicies: []string{"no_home_mount", "deny_network"}}
}

func TestConfigSnapshotCanonicalDigestPrecedenceAndSecretSafety(t *testing.T) {
	c := baseConfig()
	a, err := Freeze(1, c)
	if err != nil {
		t.Fatal(err)
	}
	// Canonical digest ignores map/slice insertion order.
	c2 := baseConfig()
	c2.CredentialRefs = []string{"PROVIDER_KEY"}
	c2.SecurityPolicies = []string{"deny_network", "no_home_mount"}
	b, _ := Freeze(1, c2)
	if a.Identity != b.Identity {
		t.Fatalf("effective config canonical digest unstable: %s vs %s", a.Identity, b.Identity)
	}
	// Precedence: owner hard limits/safety dominate defaults and global values.
	def := Defaults{Policy: "default-policy", Verification: "default-verify", OwnerHardLimits: map[string]string{"max_cost_usd": "99", "max_attempts": "5"}}
	global := baseConfig()
	global.OwnerHardLimits = map[string]string{"max_cost_usd": "5"}
	global.SecurityPolicies = []string{"global_rule"}
	owner := Config{Policy: "owner-policy", Verification: "owner-verify", SandboxImage: "owner-img@sha256:def",
		OwnerHardLimits: map[string]string{"max_cost_usd": "1.00"}, SecurityPolicies: []string{"owner_rule"}}
	eff := ResolvePrecedence(def, global, owner)
	if eff.OwnerHardLimits["max_cost_usd"] != "1.00" || eff.OwnerHardLimits["max_attempts"] != "5" ||
		eff.Policy != "owner-policy" || eff.Verification != "owner-verify" || eff.SandboxImage != "owner-img@sha256:def" ||
		len(eff.SecurityPolicies) != 1 || eff.SecurityPolicies[0] != "owner_rule" {
		t.Fatalf("precedence wrong: %+v", eff)
	}
	snap, err := Freeze(1, eff)
	if err != nil {
		t.Fatal(err)
	}
	receipt, _ := json.Marshal(ReceiptOf(snap))
	if strings.Contains(string(receipt), "RAW_SECRET_SENTINEL") || strings.Contains(string(receipt), "PROVIDER_KEY") {
		t.Fatalf("raw secret/ref leaked in receipt: %s", string(receipt))
	}
	bad := baseConfig()
	bad.CredentialRefs = []string{"api_key=RAW_SECRET_SENTINEL"}
	if _, err := Freeze(1, bad); !errors.Is(err, ErrRawSecret) {
		t.Fatalf("raw secret sentinel accepted: %v", err)
	}
	bad = baseConfig()
	bad.Policy = "Bearer RAW_SECRET_SENTINEL"
	if _, err := Freeze(1, bad); !errors.Is(err, ErrRawSecret) {
		t.Fatalf("raw secret in field accepted: %v", err)
	}
	if _, err := Freeze(0, baseConfig()); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("invalid version accepted: %v", err)
	}
}

func TestConfigSnapshotActivePinRevocationAndOwnerChange(t *testing.T) {
	pinned, err := Freeze(1, baseConfig())
	if err != nil {
		t.Fatal(err)
	}
	editedGlobal := baseConfig()
	editedGlobal.ProviderTarget = "silently-edited-target"
	active, drift, err := ResolveActive(pinned, editedGlobal, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !drift || active.Identity != pinned.Identity || active.Config.ProviderTarget != "opencode-go/fixed" {
		t.Fatalf("global edit silently changed active run: drift=%v active=%+v", drift, active)
	}
	if _, _, err := ResolveActive(pinned, editedGlobal, []string{"deny_network"}); !errors.Is(err, ErrPolicyRevoked) {
		t.Fatalf("revoked security policy did not block despite pin: %v", err)
	}
	nextCfg := baseConfig()
	nextCfg.Verification = "verify-v2"
	if _, _, err := AuthorizeChange("agent", pinned, nextCfg); !errors.Is(err, ErrNotOwner) {
		t.Fatalf("agent material change accepted: %v", err)
	}
	next, invalidated, err := AuthorizeChange("owner", pinned, nextCfg)
	if err != nil {
		t.Fatal(err)
	}
	if !invalidated || next.Identity == pinned.Identity || next.Version != 2 {
		t.Fatalf("owner change did not create new identity/invalidate evidence: next=%+v invalidated=%v", next, invalidated)
	}
}
