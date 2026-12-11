package discovery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
)

func TestStageForBindsDurableResourceAndRequiresObservedPhysicalStage(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	id := "intent-a"
	h := sha256.Sum256([]byte(id))
	base := filepath.Join(root, "stage-root")
	if err := os.Mkdir(base, 0o700); err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(base, hex.EncodeToString(h[:]))
	past := recovery.Intent{ID: id}
	expected := map[string]Effect{"staging\x00" + canonicalPathKey(stage): {Kind: "staging", Resource: stage, State: "expected"}}
	if got, _, err := stageFor(past, expected, nil); err != nil || got != stage {
		t.Fatalf("expected stage: %q %v", got, err)
	}
	observed := map[string]Effect{"staging\x00" + canonicalPathKey(stage): {Kind: "staging", Resource: stage, State: "observed"}}
	if _, _, err := stageFor(past, observed, nil); err == nil {
		t.Fatal("observed stage missing on disk accepted")
	}
	if err := os.Mkdir(stage, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stageFor(past, observed, nil); err != nil {
		t.Fatalf("materialized observed stage refused: %v", err)
	}
}

func TestOutputForRejectsPathThatDiffersFromIntentBoundary(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	id := "intent-a"
	h := sha256.Sum256([]byte(id))
	base := filepath.Join(root, "stage-root")
	if err := os.Mkdir(base, 0o700); err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(base, hex.EncodeToString(h[:]))
	past := recovery.Intent{ID: id}
	good := filepath.Join(base, ".outputs", hex.EncodeToString(h[:])+".jsonl")
	ledger := map[string]Effect{
		"staging\x00" + canonicalPathKey(stage): {Kind: "staging", Resource: stage, State: "expected"},
		"output\x00" + canonicalPathKey(good):   {Kind: "output", Resource: good, State: "expected", ExpectedIdentity: string(make([]byte, 64))},
	}
	if got, _, err := outputFor(past, ledger, nil); err != nil || got != good {
		t.Fatalf("bound output: %q %v", got, err)
	}
	bad := filepath.Join(base, "elsewhere.jsonl")
	badLedger := map[string]Effect{
		"staging\x00" + canonicalPathKey(stage): {Kind: "staging", Resource: stage, State: "expected"},
		"output\x00" + canonicalPathKey(bad):    {Kind: "output", Resource: bad, State: "expected"},
	}
	if _, _, err := outputFor(past, badLedger, nil); err == nil {
		t.Fatal("output outside the intent boundary accepted")
	}
}

func TestVerifierRejectsUncertainOrUnjournaledOutput(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	id := "intent-a"
	h := sha256.Sum256([]byte(id))
	out := filepath.Join(root, ".outputs", hex.EncodeToString(h[:])+".jsonl")
	if err := os.MkdirAll(filepath.Dir(out), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("row\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	past := recovery.Intent{ID: id}
	ledger := map[string]Effect{"output\x00" + canonicalPathKey(out): {Kind: "output", Resource: out, State: "uncertain", ExpectedIdentity: hex.EncodeToString(h[:])}}
	if _, err := (&Discovery{}).verifyOutputs(context.Background(), root, []recovery.Intent{past}, map[string]map[string]Effect{id: ledger}); err == nil {
		t.Fatal("uncertain output accepted")
	}
}
