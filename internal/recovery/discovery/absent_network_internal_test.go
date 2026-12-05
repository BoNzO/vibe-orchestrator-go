package discovery

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
)

func TestAbsentNetworkAcknowledgementRequiresDerivedResourceAndProof(t *testing.T) {
	i := recovery.Intent{ID: "intent-absent"}
	h := sha256.Sum256([]byte(i.ID))
	name := "vibe-m2-" + hex.EncodeToString(h[:12])
	e := Effect{Kind: "runtime", Resource: "network:" + name, ExpectedIdentity: "internal-bridge", State: "absent", Identity: "sha256:" + strings.Repeat("a", 64)}
	if !acknowledgedRuntimeEffect(i, e) {
		t.Fatal("attested absent network rejected")
	}
	e.Resource = "network:unrelated"
	if acknowledgedRuntimeEffect(i, e) {
		t.Fatal("unrelated absent effect accepted")
	}
	e.Resource = "network:" + name
	e.Identity = "unverified"
	if acknowledgedRuntimeEffect(i, e) {
		t.Fatal("unverified absence accepted")
	}
}

func TestAbsentRelayAcknowledgementRequiresDerivedResourceAndProof(t *testing.T) {
	i := recovery.Intent{ID: "intent-relay-absent"}
	h := sha256.Sum256([]byte(i.ID))
	relay := "vibe-m2-relay-" + hex.EncodeToString(h[:12])
	e := Effect{Kind: "runtime", Resource: "relay:" + relay, ExpectedIdentity: "sha256:" + strings.Repeat("b", 64), State: "absent", Identity: "sha256:" + strings.Repeat("a", 64)}
	if !acknowledgedRuntimeEffect(i, e) {
		t.Fatal("attested absent relay rejected")
	}
	e.Resource = "relay:unrelated"
	if acknowledgedRuntimeEffect(i, e) {
		t.Fatal("unrelated absent relay accepted")
	}
	e.Resource = "relay-create:" + relay
	e.ExpectedIdentity = relay
	if !acknowledgedRuntimeEffect(i, e) {
		t.Fatal("attested absent relay creation rejected")
	}
}
