package podmanruntime

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNetworkMutationUsesAttestedImmutableIdentity(t *testing.T) {
	id := strings.Repeat("a", 64)
	observed, err := networkMutationIdentity(context.Background(), "network-create", "fixture-net", func(context.Context, string) (string, error) { return id, nil })
	if err != nil || observed != id {
		t.Fatalf("network identity %q %v", observed, err)
	}
	if _, err := networkMutationIdentity(context.Background(), "network-create", "fixture-net", func(context.Context, string) (string, error) { return "fixture-net", nil }); err == nil {
		t.Fatal("mutable network name accepted")
	}
	if _, err := networkMutationIdentity(context.Background(), "network-create", "fixture-net", func(context.Context, string) (string, error) { return "", errors.New("inspect failed") }); err == nil {
		t.Fatal("unattested network accepted")
	}
	ordinary, err := networkMutationIdentity(context.Background(), "container-stop", id, nil)
	if err != nil || ordinary != id {
		t.Fatal("ordinary container identity changed")
	}
}

func TestRelayCreateMutationUsesReturnedContainerID(t *testing.T) {
	id := strings.Repeat("b", 64)
	got, err := mutationIdentity(context.Background(), "relay-create", "relay-name", []byte(id+"\n"), nil)
	if err != nil || got != id {
		t.Fatalf("relay identity %q %v", got, err)
	}
	if _, err := mutationIdentity(context.Background(), "relay-create", "relay-name", []byte("relay-name\n"), nil); err == nil {
		t.Fatal("mutable relay name accepted")
	}
}

func TestNetworkIdentityInspectsPrivateNetwork(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "podman")
	id := strings.Repeat("a", 64)
	script := "#!/bin/sh\nprintf '%s\\n' '[{\"Name\":\"fixture-net\",\"ID\":\"" + id + "\",\"Driver\":\"bridge\",\"Internal\":true}]'\n"
	if err := os.WriteFile(binary, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	r, err := New(binary, "", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.networkIdentity(context.Background(), "fixture-net")
	if err != nil || got != id {
		t.Fatalf("attested network: %q %v", got, err)
	}
	if _, err := r.networkIdentity(context.Background(), "wrong-net"); err == nil {
		t.Fatal("wrong network accepted")
	}
}

func TestNetworkRecoveryAttestsDedicatedEmptyRuntime(t *testing.T) {
	id := strings.Repeat("a", 64)
	bin := fakePodman(t, `case "$*" in
  *info*format*) printf '/var/tmp/graph|/var/tmp/run|true\n' ;;
  *ps*all*) : ;;
  *network*ls*) printf 'podman\nfixture-net\n' ;;
  *network*inspect*) printf '[{"Name":"fixture-net","ID":"`+id+`","Driver":"bridge","Internal":true}]\n' ;;
  *wc*-c*) printf '0 /var/tmp/graph/recovery-artifacts/missing.json\n' ;;
  *) exit 1 ;;
esac`)
	r, err := NewMachine(bin, "fixture-vm", StorageConfig{Root: "/var/tmp/graph", RunRoot: "/var/tmp/run"}, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.AttestNetworkRecovery(context.Background(), "fixture-net", nil)
	if err != nil || got != id {
		t.Fatalf("network recovery attestation: %q %v", got, err)
	}
	if err := r.AttestAbsentNetworkRecovery(context.Background(), "missing", map[string]string{"fixture-net": id}, "/var/tmp/graph/recovery-artifacts/missing.json"); err != nil {
		t.Fatalf("absent network attestation: %v", err)
	}
}
