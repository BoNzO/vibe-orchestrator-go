package capability

import (
	"testing"
)

func baseKey() Key {
	return Key{OpenCodeVersion: "1.18.34", Profile: "provider-fixed", GatewayTarget: "opencode-go", SandboxEnv: "podman-rootless", ConfigDigest: "cfg-v1"}
}

func TestCapabilityRegistryProvenanceAndEvaluate(t *testing.T) {
	reg, err := New(1)
	if err != nil {
		t.Fatal(err)
	}
	key := baseKey()
	if err := reg.Record(key, Entry{Capability: StructuredOutput, Status: Supported, Provenance: Tested, Version: "1.18.34"}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Record(key, Entry{Capability: UsageReporting, Status: Supported, Provenance: Observed, Version: "gateway-v1", Limitations: []string{"unknown cost on missing final usage"}}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Record(key, Entry{Capability: IsolationControls, Status: Supported, Provenance: Declared, Version: "declared-only"}); err != nil {
		t.Fatal(err)
	}
	if err := reg.Record(key, Entry{Capability: Cancellation, Status: Unsupported, Provenance: Tested, Version: "1.18.34"}); err != nil {
		t.Fatal(err)
	}
	// Declared support alone does not establish sandbox enforcement.
	ev := reg.Evaluate(key, []Requirement{{Capability: StructuredOutput, Required: true}, {Capability: IsolationControls, Required: true}})
	if ev.Allowed || len(ev.Denied) != 1 || ev.Denied[0] != IsolationControls+":DECLARED_ONLY" {
		t.Fatalf("declared isolation accepted: %+v", ev)
	}
	// Required unknown and unsupported fail closed; optional unavailable is disabled/reported.
	ev = reg.Evaluate(key, []Requirement{
		{Capability: StructuredOutput, Required: true},
		{Capability: ContextSize, Required: true},
		{Capability: Cancellation, Required: false},
		{Capability: UsageReporting, Required: true},
	})
	if ev.Allowed || len(ev.Unknown) != 1 || ev.Unknown[0] != ContextSize || len(ev.Disabled) != 1 || ev.Disabled[0] != Cancellation+":UNSUPPORTED" {
		t.Fatalf("evaluation wrong: %+v", ev)
	}
	if len(ev.Limitations) == 0 {
		t.Fatal("limitations not reported")
	}
	if err := reg.Record(key, Entry{Capability: "unknown_cap", Status: Supported, Provenance: Tested, Version: "1"}); err == nil {
		t.Fatal("unknown capability name accepted")
	}
	if err := reg.Record(key, Entry{Capability: StructuredOutput, Status: Supported, Provenance: "guess", Version: "1"}); err == nil {
		t.Fatal("invalid provenance accepted")
	}
}

func TestCapabilityRegistryReprobeOnMaterialChange(t *testing.T) {
	reg, _ := New(1)
	oldKey := baseKey()
	_ = reg.Record(oldKey, Entry{Capability: IsolationControls, Status: Supported, Provenance: Tested, Version: "probe-v1"})
	newKey := oldKey
	newKey.ConfigDigest = "cfg-v2"
	if !NeedsReprobe(oldKey, newKey) {
		t.Fatal("material config change did not require reprobe")
	}
	next, err := reg.VersionedCopy(2, oldKey, newKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := next.Entries[keyID(newKey)]; ok {
		t.Fatal("new key inherited stale probe entries")
	}
	ev := next.Evaluate(newKey, []Requirement{{Capability: IsolationControls, Required: true}})
	if ev.Allowed {
		t.Fatalf("stale entry authorized new config: %+v", ev)
	}
	// Same key version bump preserves entries.
	same, err := reg.VersionedCopy(2, oldKey, oldKey)
	if err != nil {
		t.Fatal(err)
	}
	if !same.Evaluate(oldKey, []Requirement{{Capability: IsolationControls, Required: true}}).Allowed {
		t.Fatal("same key lost validated inventory")
	}
	if len(reg.RecordedKeys()) != 1 {
		t.Fatal("recorded keys wrong")
	}
}
