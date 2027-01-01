package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

const browserFixtureRunID = "run-e2e"

type browserEvidenceScenario struct {
	SchemaVersion     int    `json:"schema_version"`
	RunID             string `json:"run_id"`
	RunStatus         string `json:"run_status"`
	Candidate         string `json:"candidate_commit"`
	VerifiedCandidate string `json:"verified_candidate_commit"`
	ManifestHash      string `json:"verification_manifest_hash"`
	Criterion         string `json:"criterion"`
	Applicable        bool   `json:"applicable"`
	Historical        bool   `json:"historical"`
	Invalidation      string `json:"invalidation_reason,omitempty"`
	DeliverySHA256    string `json:"delivery_sha256,omitempty"`
}

// TestBrowserEvidenceFixtures also exports the two workspaces for a real
// browser test when explicitly requested. Default test runs use t.TempDir.
func TestBrowserEvidenceFixtures(t *testing.T) {
	root := browserFixtureRoot(t)
	config, err := os.ReadFile("../../config/orchestrator.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"current", "historical"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(root, name)
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			dir, err := filepath.EvalSymlinks(dir)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "vibe.yaml")
			yaml := strings.Replace(string(config), "storage: {}", "storage:\n  path: state.db", 1)
			if yaml == string(config) {
				t.Fatal("example config changed its default storage layout")
			}
			e2eWrite(t, path, []byte(yaml))
			cfg, err := contracts.LoadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			fixture := seedHardenedEvidence(t, dir, "trusted-run")
			scenario := prepareBrowserEvidence(t, dir, name == "historical", fixture)
			assertBrowserServer(t, dir, cfg, fixture.db, scenario)
			raw, err := json.MarshalIndent(scenario, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			e2eWrite(t, filepath.Join(dir, "scenario.json"), append(raw, '\n'))
		})
	}
}

func browserFixtureRoot(t *testing.T) string {
	t.Helper()
	output := os.Getenv("VIBE_BROWSER_FIXTURE_OUT")
	if output == "" {
		return t.TempDir()
	}
	tmp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(output))
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, filepath.Base(output))
	rel, err := filepath.Rel(tmp, root)
	if err != nil || !filepath.IsAbs(output) || rel == "." || !filepath.IsLocal(rel) {
		t.Fatal("VIBE_BROWSER_FIXTURE_OUT must be a new absolute path under the system temporary directory")
	}
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	return root
}

func prepareBrowserEvidence(t *testing.T, dir string, historical bool, f hardenedEvidenceFixture) browserEvidenceScenario {
	t.Helper()
	ctx := context.Background()
	m := f.runManifest
	want := browserEvidenceScenario{
		RunID: browserFixtureRunID, RunStatus: "completed", Candidate: m.CandidateCommit, VerifiedCandidate: m.CandidateCommit,
		ManifestHash: m.ManifestHash, Criterion: "FR-01", Applicable: !historical, Historical: historical,
	}
	if err := f.db.QueryRowContext(ctx, "SELECT MAX(version) FROM schema_migrations").Scan(&want.SchemaVersion); err != nil || want.SchemaVersion != storage.SchemaVersion() {
		t.Fatalf("fixture schema = %d, want %d, err=%v", want.SchemaVersion, storage.SchemaVersion(), err)
	}
	observed := false
	for _, result := range m.Results {
		for _, evidence := range result.FunctionalEvidence {
			if result.Passed && evidence.RequirementID == want.Criterion && evidence.TestName == "TestMarker" && evidence.Observed && evidence.Passed {
				observed = true
			}
		}
	}
	if m.Scope != verification.ScopeRun || m.Status != verification.StatusPassed || !observed {
		t.Fatal("fixture is missing a passed run-scope manifest with observed acceptance")
	}
	cfg := orchestrator.LoopConfig{RunID: want.RunID, RunDir: dir, CorrelationID: "browser"}
	journal := orchestrator.NewLocalLoopJournal(f.db)
	if historical {
		// Record a new local commit and execution result, keeping the old
		// manifest intact. The verifying run cannot complete on stale proof.
		e2eWrite(t, filepath.Join(f.repo, "app.txt"), []byte("unverified candidate\n"))
		e2eGit(t, f.repo, "commit", "-qam", "unverified candidate")
		want.Candidate = e2eGit(t, f.repo, "rev-parse", "HEAD")
		recordFixtureCandidate(t, f.db, f.repo, "intent-e2e-next", m.CandidateCommit, want.Candidate, "")
		want.RunStatus, want.Invalidation = "verifying", "candidate_changed"
		if err := orchestrator.ApplyRunCompletion(ctx, f.db, want.RunID, orchestrator.FinalGate{}, "fixture", "browser"); !errors.Is(err, verification.ErrNotApplicable) {
			t.Fatalf("completion with historical evidence: %v", err)
		}
		if _, err := orchestrator.WriteDeliveryManifest(ctx, f.db, journal, cfg); err == nil || !strings.Contains(err.Error(), "functional coverage") {
			t.Fatalf("delivery with historical evidence: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "delivery-manifest.json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected historical delivery manifest: %v", err)
		}
		return want
	}

	if _, err := f.db.ExecContext(ctx, "INSERT INTO offline_run_scopes(run_id,workspace,baseline) VALUES(?,?,?)",
		want.RunID, f.repo, m.BaselineCommit); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.EnsureRunConfig(ctx, f.db, want.RunID, orchestrator.ConfigFingerprint(cfg), "fixture", "browser"); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApplyRunCompletion(ctx, f.db, want.RunID, orchestrator.FinalGate{}, "fixture", "browser"); err != nil {
		t.Fatal(err)
	}
	digest, err := orchestrator.WriteDeliveryManifest(ctx, f.db, journal, cfg)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "delivery-manifest.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(raw)
	var delivery orchestrator.DeliveryManifest
	if err := json.Unmarshal(raw, &delivery); err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(hash[:]) != digest || delivery.Candidate != want.Candidate || delivery.Completion != want.RunStatus ||
		len(delivery.Functional) != 1 || delivery.Functional[0].RequirementID != want.Criterion || !slices.ContainsFunc(delivery.Functional[0].Proofs, func(p orchestrator.FunctionalProofSummary) bool {
		return p.ManifestID == m.ID && p.EvidenceDigest == m.ManifestHash && p.CandidateCommit == want.Candidate
	}) {
		t.Fatalf("delivery manifest does not link the current evidence: %+v", delivery)
	}
	want.DeliverySHA256 = digest
	return want
}

func assertBrowserServer(t *testing.T, dir string, cfg contracts.Config, db *storage.DB, want browserEvidenceScenario) {
	t.Helper()
	server, err := NewServer(db, cfg, dir, "synthetic-browser-test", nil)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx, listener) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("dashboard shutdown: %v", err)
		}
	}()
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{}}
	defer client.CloseIdleConnections()
	base := "http://" + listener.Addr().String()
	get := func(route string) []byte {
		t.Helper()
		response, err := client.Get(base + route)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = response.Body.Close() }()
		body, err := io.ReadAll(response.Body)
		if err != nil || response.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: %d %v %s", route, response.StatusCode, err, body)
		}
		return body
	}
	if body := get("/v2"); !strings.Contains(string(body), `id="evidence-body"`) {
		t.Fatal("Mission Control did not serve its Evidence panel")
	}
	route := "/api/v1/runs/" + want.RunID
	var board Board
	if err := json.Unmarshal(get(route+"/board"), &board); err != nil || board.RunID != want.RunID || board.Status != want.RunStatus {
		t.Fatalf("board: %+v, %v", board, err)
	}
	var evidence EvidenceView
	if err := json.Unmarshal(get(route+"/evidence"), &evidence); err != nil {
		t.Fatal(err)
	}
	v := evidence.Verification
	if evidence.RunID != want.RunID || !evidence.Available || evidence.Candidate == nil || evidence.Candidate.Commit != want.Candidate ||
		!v.Available || v.ManifestHash != want.ManifestHash || v.Status != verification.StatusPassed ||
		v.Applicable != want.Applicable || v.Historical != want.Historical || v.Invalidation != want.Invalidation {
		t.Fatalf("evidence: %+v, want %+v", evidence, want)
	}
	if want.Applicable && (v.ApplicabilityLevel != "full" || !slices.Contains(v.Fulfilled, want.Criterion)) {
		t.Fatalf("current evidence missing full applicability or fulfillment: %+v", v)
	}
}
