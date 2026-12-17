package offline

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func privateCampaignRoot(t *testing.T, parent, name string) string {
	t.Helper()
	root := filepath.Join(parent, name)
	for _, dir := range []string{root, filepath.Join(root, "proofs"), filepath.Join(root, "stages")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func seedCampaignRoots(t *testing.T) (string, *storage.DB, string, string, string) {
	t.Helper()
	ctx := context.Background()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(parent, "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	rootA := privateCampaignRoot(t, parent, "slot-a")
	rootB := privateCampaignRoot(t, parent, "slot-b")
	rootC := privateCampaignRoot(t, parent, "slot-c")
	ledger, err := campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().UTC().Add(time.Hour)
	if err := ledger.Start(ctx, campaign.Config{
		ID: "m5", ProtocolSHA256: strings.Repeat("a", 64), GlobalCapUSD: 10.70, PerRunCapUSD: 3.21, Deadline: deadline,
		Slots: []campaign.Slot{
			{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"},
			{Slot: 2, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 2, Arm: "C"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := ledger.Start(ctx, campaign.Config{
		ID: "other", ProtocolSHA256: strings.Repeat("b", 64), GlobalCapUSD: 10.70, PerRunCapUSD: 3.21, Deadline: deadline,
		Slots: []campaign.Slot{{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := ledger.AdmitRunWithRoot(ctx, "m5", 1, "run-a", rootA, "fixture-a"); err != nil {
		t.Fatal(err)
	}
	if err := ledger.AdmitRunWithRoot(ctx, "m5", 2, "run-b", rootB, "fixture-b"); err != nil {
		t.Fatal(err)
	}
	if err := ledger.AdmitRunWithRoot(ctx, "other", 1, "run-c", rootC, "fixture-c"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return parent, db, rootA, rootB, rootC
}

func TestProductVerifierCampaignRootsScopeAndRestart(t *testing.T) {
	ctx := context.Background()
	parent, db, rootA, rootB, rootC := seedCampaignRoots(t)
	proofs := filepath.Join(rootB, "proofs")
	v, err := NewProductVerifier(db, proofs, filepath.Join(rootB, "stages"), rootB)
	if err != nil {
		t.Fatal(err)
	}
	v, err = v.WithGuestMapping("/fence", rootB)
	if err != nil {
		t.Fatal(err)
	}
	v, err = v.WithCampaignRoots(ctx, "m5", "run-b", rootB, "fixture-b")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ run, resource, want string }{
		{"run-a", filepath.Join(rootA, "stages", "x"), filepath.Join(rootA, "stages", "x")},
		{"run-a", "/fence/source/app.txt", filepath.Join(rootA, "source", "app.txt")},
		{"run-b", "/fence/source", filepath.Join(rootB, "source")},
		{"run-b", filepath.Join(rootB, "stages", "y"), filepath.Join(rootB, "stages", "y")},
	} {
		got, err := v.MapRunResource(tc.run, tc.resource)
		if err != nil || got != tc.want {
			t.Fatalf("map %s %q = %q, %v; want %q", tc.run, tc.resource, got, err, tc.want)
		}
	}
	for _, tc := range []struct{ run, resource string }{
		{"run-c", filepath.Join(rootC, "stages", "x")},
		{"missing", filepath.Join(rootA, "stages", "x")},
		{"run-b", filepath.Join(rootC, "stages", "x")},
		{"run-b", filepath.Join(rootB, "..", "escape")},
		{"run-b", "/fence/../escape"},
		{"run-b", ""},
		{"run-b", "/fence/a\x00b"},
	} {
		if got, err := v.MapRunResource(tc.run, tc.resource); err == nil {
			t.Fatalf("unsafe mapping %s %q accepted as %q", tc.run, tc.resource, got)
		}
	}

	// Restart: the registry and trust decision survive a fresh database handle.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db2, err := storage.Open(filepath.Join(parent, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db2.Close() }()
	if err := db2.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	v2, err := NewProductVerifier(db2, proofs, filepath.Join(rootB, "stages"), rootB)
	if err != nil {
		t.Fatal(err)
	}
	v2, err = v2.WithGuestMapping("/fence", rootB)
	if err != nil {
		t.Fatal(err)
	}
	if v2, err = v2.WithCampaignRoots(ctx, "m5", "run-b", rootB, "fixture-b"); err != nil {
		t.Fatal(err)
	}
	if got, err := v2.MapRunResource("run-a", "/fence/source"); err != nil || got != filepath.Join(rootA, "source") {
		t.Fatalf("mapping after restart: %q %v", got, err)
	}
}

func TestProductVerifierCampaignRootBindingRefusesForeignAndUnregisteredRoots(t *testing.T) {
	ctx := context.Background()
	_, db, rootA, rootB, rootC := seedCampaignRoots(t)
	proofs := filepath.Join(rootB, "proofs")
	build := func(roots ...string) *ProductVerifier {
		t.Helper()
		v, err := NewProductVerifier(db, proofs, roots...)
		if err != nil {
			t.Fatal(err)
		}
		v, err = v.WithGuestMapping("/fence", rootB)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	cases := []struct {
		name          string
		campaign      string
		run           string
		root          string
		identity      string
		roots         []string
		wantSubstring string
	}{
		{"wrong-identity", "m5", "run-b", rootB, "fixture-a", []string{rootB}, "identity mismatch"},
		{"unregistered-current-run", "m5", "run-d", rootB, "fixture-d", []string{rootB}, "not registered"},
		{"foreign-campaign-root", "m5", "run-c", rootC, "fixture-c", []string{rootC}, "not registered"},
		{"current-root-outside-verifier", "m5", "run-b", rootC, "fixture-b", []string{rootA, rootB}, "outside trusted roots"},
		{"root-differs-guest-mapping", "m5", "run-a", rootA, "fixture-a", []string{rootA, rootB}, "differs from guest mapping"},
	}
	for _, tc := range cases {
		if tc.name == "foreign-campaign-root" || tc.name == "current-root-outside-verifier" || tc.name == "root-differs-guest-mapping" {
			// Build a verifier whose guest mapping is valid for rootB.
			v, err := NewProductVerifier(db, proofs, tc.roots...)
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "foreign-campaign-root" {
				v, err = v.WithGuestMapping("/fence", rootC)
			} else {
				v, err = v.WithGuestMapping("/fence", rootB)
			}
			if err != nil {
				t.Fatal(err)
			}
			_, err = v.WithCampaignRoots(ctx, tc.campaign, tc.run, tc.root, tc.identity)
			if err == nil || !strings.Contains(err.Error(), tc.wantSubstring) {
				t.Fatalf("%s: got %v want substring %q", tc.name, err, tc.wantSubstring)
			}
			continue
		}
		_, err := build(tc.roots...).WithCampaignRoots(ctx, tc.campaign, tc.run, tc.root, tc.identity)
		if err == nil || !strings.Contains(err.Error(), tc.wantSubstring) {
			t.Fatalf("%s: got %v want substring %q", tc.name, err, tc.wantSubstring)
		}
	}
}

func TestProductVerifierCampaignRootArtifactsFailClosed(t *testing.T) {
	ctx := context.Background()
	_, db, rootA, rootB, _ := seedCampaignRoots(t)
	v, err := NewProductVerifier(db, filepath.Join(rootB, "proofs"), filepath.Join(rootB, "stages"), rootB)
	if err != nil {
		t.Fatal(err)
	}
	if v, err = v.WithGuestMapping("/fence", rootB); err != nil {
		t.Fatal(err)
	}
	if v, err = v.WithCampaignRoots(ctx, "m5", "run-b", rootB, "fixture-b"); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(rootB, "stages", "alias")
	if err := os.Symlink(filepath.Join(rootA, "stages"), link); err != nil {
		t.Fatal(err)
	}
	if err := v.safeArtifact(link, true); err == nil {
		t.Fatal("symlink artifact accepted")
	}
	if err := v.safeArtifact(filepath.Join(rootB, "stages", "missing"), true); err == nil {
		t.Fatal("missing artifact accepted")
	}
	text := filepath.Join(rootB, "stages", "text")
	if err := os.WriteFile(text, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := v.safeArtifact(text, true); err == nil {
		t.Fatal("wrong artifact type accepted")
	}
}
