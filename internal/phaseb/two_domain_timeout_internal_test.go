package phaseb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type twoDomainLauncher struct {
	defaultRoot string
	stageRoots  map[string]string
	db          *storage.DB
	gw          *gateway.Gateway
}

func (l *twoDomainLauncher) rootFor(id string) string {
	if root := l.stageRoots[id]; root != "" {
		return root
	}
	return l.defaultRoot
}

func (l *twoDomainLauncher) StagePath(id string) string {
	h := sha256.Sum256([]byte(id))
	return filepath.Join(l.rootFor(id), hex.EncodeToString(h[:]))
}

func (l *twoDomainLauncher) OutputPath(id string) string {
	return filepath.Join(l.rootFor(id), ".outputs", filepath.Base(l.StagePath(id))+".jsonl")
}

func (l *twoDomainLauncher) ObserveRetainedAll(_ context.Context, history []recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	out := make([]podmanruntime.RetainedEffect, 0, len(history))
	for _, i := range history {
		h := sha256.Sum256([]byte(i.ID))
		out = append(out, podmanruntime.RetainedEffect{IntentID: i.ID, ID: hex.EncodeToString(h[:]), Status: "exited", Stage: l.StagePath(i.ID)})
	}
	return out, nil
}

func (l *twoDomainLauncher) Launch(ctx context.Context, i recovery.Intent, lease *workspace.Lease, _ opencode.RunConfig) (opencode.Outcome, error) {
	j := sqlitejournal.Journal{DB: l.db}
	stage := l.StagePath(i.ID)
	if err := j.ExpectEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return opencode.Outcome{}, err
	}
	if _, err := workspace.ExportBaseline(ctx, lease, i.CheckpointCommit, stage, workspace.BaselineLimits{MaxFiles: 20, MaxFileBytes: 4096, MaxTotalBytes: 16384}); err != nil {
		return opencode.Outcome{}, err
	}
	if err := j.ObserveEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return opencode.Outcome{}, err
	}
	if l.gw != nil {
		token, err := l.gw.Authorize(i.ID, gateway.Route{Provider: "opencode-go", Model: "m", Path: "/v1/chat/completions"}, gateway.Limits{
			MaxRequests: 2, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 32,
			MaxCostUSD: 1, MaxRequestCostUSD: 0.1, Timeout: time.Second,
		}, time.Now().Add(time.Minute))
		if err != nil {
			return opencode.Outcome{}, fmt.Errorf("gateway authorize: %w", err)
		}
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"m","stream":true,"max_tokens":8}`))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Vibe-Intent", i.ID)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		l.gw.ServeHTTP(rec, req)
		if _, sumErr := l.gw.Summary(i.ID); sumErr != nil {
			revokeErr := l.gw.Revoke(i.ID)
			return opencode.Outcome{}, fmt.Errorf("upstream timeout before usage: summary=%v revoke=%v (status=%d)", sumErr, revokeErr, rec.Code)
		}
		if err := l.gw.Revoke(i.ID); err != nil {
			return opencode.Outcome{}, err
		}
	}
	if err := os.WriteFile(filepath.Join(stage, "app.txt"), []byte("candidate "+i.ID+"\n"), 0o600); err != nil {
		return opencode.Outcome{}, err
	}
	name := "vibe-" + filepath.Base(stage)
	if err := j.ExpectEffect(ctx, i.ID, "container", name, "fixture-image"); err != nil {
		return opencode.Outcome{}, err
	}
	cid := sha256.Sum256([]byte(i.ID))
	if err := j.ObserveEffect(ctx, i.ID, "container", name, hex.EncodeToString(cid[:])); err != nil {
		return opencode.Outcome{}, err
	}
	raw := []byte("{\"type\":\"step_finish\",\"sessionID\":\"fixture\",\"part\":{\"reason\":\"stop\"}}\n")
	hash := sha256.Sum256(raw)
	outHash := hex.EncodeToString(hash[:])
	output := l.OutputPath(i.ID)
	if err := j.ExpectEffect(ctx, i.ID, "output", output, outHash); err != nil {
		return opencode.Outcome{}, err
	}
	if err := os.WriteFile(output, raw, 0o600); err != nil {
		return opencode.Outcome{}, err
	}
	if err := j.ObserveEffect(ctx, i.ID, "output", output, outHash); err != nil {
		return opencode.Outcome{}, err
	}
	return opencode.Outcome{SessionID: "fixture", Result: opencode.Result{SessionID: "fixture", TerminalReason: "stop"}, OutputHash: outHash}, nil
}

func twoDomainRepo(t *testing.T, root, name string) (source, base string) {
	t.Helper()
	source = filepath.Join(root, name+"-source")
	for _, dir := range []string{source, filepath.Join(root, name+"-control"), filepath.Join(root, name+"-stages", ".outputs"), filepath.Join(root, name+"-records"), filepath.Join(root, name+"-proofs")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", source}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=TwoDomain", "GIT_AUTHOR_EMAIL=two@example.invalid", "GIT_COMMITTER_NAME=TwoDomain", "GIT_COMMITTER_EMAIL=two@example.invalid")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(source, "app.txt"), []byte("baseline\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git("add", "app.txt")
	git("commit", "-qm", "baseline")
	return source, git("rev-parse", "HEAD")
}

// TestHermeticTwoDomainSettlementAndUpstreamTimeoutFailsClosed drives two
// consecutive fixture domains over one shared campaign journal. Domain A
// settles a complete worker result; domain B hits a real gateway upstream
// timeout before any usage arrives. The uncertain call must stay unknown with
// its reservation intact, never be observed as success, and no replay may run.
func TestHermeticTwoDomainSettlementAndUpstreamTimeoutFailsClosed(t *testing.T) {
	ctx := context.Background()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	rootA := filepath.Join(parent, "domain-a")
	rootB := filepath.Join(parent, "domain-b")
	for _, root := range []string{rootA, rootB} {
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	db, err := storage.Open(filepath.Join(parent, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	for _, runID := range []string{"run-a", "run-b"} {
		if err := db.CreateRun(ctx, db, runID, "created", "h", "prd.md"); err != nil {
			t.Fatal(err)
		}
	}
	ledger, err := campaign.New(db)
	if err != nil {
		t.Fatal(err)
	}
	const campaignID = "m5-two-domain-timeout"
	if err := ledger.Start(ctx, campaign.Config{
		ID: campaignID, ProtocolSHA256: strings.Repeat("a", 64),
		GlobalCapUSD: 10.70, PerRunCapUSD: 3.21,
		Deadline: time.Now().UTC().Add(time.Hour),
		Slots: []campaign.Slot{
			{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"},
			{Slot: 2, Block: "P2-R1", Project: "P2", Repetition: 1, Position: 2, Arm: "C"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := ledger.AdmitRunWithRoot(ctx, campaignID, 1, "run-a", rootA, "fixture-domain-a"); err != nil {
		t.Fatal(err)
	}
	sourceA, baseA := twoDomainRepo(t, rootA, "a")
	stagesA := filepath.Join(rootA, "a-stages")
	launcherA := &twoDomainLauncher{defaultRoot: stagesA, db: db}
	pipelineA, err := offline.New(filepath.Join(rootA, "a-control"), filepath.Join(rootA, "a-records"), filepath.Join(rootA, "a-proofs"), db, idleCampaignAuditRuntime{}, launcherA, workspace.CandidateLimits{MaxChanges: 2, MaxFileBytes: 4096, MaxTotalBytes: 16384})
	if err != nil {
		t.Fatal(err)
	}
	_, resultA, err := pipelineA.Execute(ctx, admission.Request{IntentID: "intent-a", RunID: "run-a", Workspace: sourceA, Baseline: baseA}, opencode.RunConfig{}, []workspace.CandidateChange{{Path: "app.txt"}}, "")
	if err != nil {
		t.Fatalf("domain A settlement failed: %v", err)
	}
	intentA, err := db.GetExecutionIntent(ctx, "intent-a")
	if err != nil || intentA.Phase != "settled" || intentA.Outcome != "completed" {
		t.Fatalf("domain A intent = %+v err=%v, want settled completed", intentA, err)
	}
	if resultA.CandidateCommit == "" || resultA.OutputHash == "" || resultA.Evidence == "" {
		t.Fatalf("domain A result incomplete: %+v", resultA)
	}
	if err := ledger.CompleteRun(ctx, campaignID, "run-a", campaign.RunCompleted); err != nil {
		t.Fatal(err)
	}

	// Domain B is a fresh fixture root; the shared database still holds A.
	if err := ledger.AdmitRunWithRoot(ctx, campaignID, 2, "run-b", rootB, "fixture-domain-b"); err != nil {
		t.Fatal(err)
	}
	sourceB, baseB := twoDomainRepo(t, rootB, "b")
	stagesB := filepath.Join(rootB, "b-stages")
	var upstreamCalls int
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer upstream.Close()
	gw, err := gateway.NewDurable(upstream.URL, []byte("provider-key"), upstream.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	guard, err := ledger.GatewayGuard(campaignID)
	if err != nil {
		t.Fatal(err)
	}
	gw.SetCampaignGuard(guard)
	launcherB := &twoDomainLauncher{
		defaultRoot: stagesB,
		stageRoots:  map[string]string{"intent-a": stagesA, "intent-b": stagesB},
		db:          db,
		gw:          gw,
	}
	pipelineB, err := offline.New(filepath.Join(rootB, "b-control"), filepath.Join(rootB, "b-records"), filepath.Join(rootB, "b-proofs"), db, idleCampaignAuditRuntime{}, launcherB, workspace.CandidateLimits{MaxChanges: 2, MaxFileBytes: 4096, MaxTotalBytes: 16384})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = pipelineB.Execute(ctx, admission.Request{IntentID: "intent-b", RunID: "run-b", Workspace: sourceB, Baseline: baseB}, opencode.RunConfig{}, []workspace.CandidateChange{{Path: "app.txt"}}, "")
	if err == nil || !strings.Contains(err.Error(), "upstream timeout before usage") {
		t.Fatalf("domain B timeout was not fail-closed: %v", err)
	}
	if upstreamCalls != 1 {
		t.Fatalf("upstream calls = %d, want exactly 1", upstreamCalls)
	}
	intentB, err := db.GetExecutionIntent(ctx, "intent-b")
	if err != nil || intentB.Phase != "authorized" || intentB.Outcome == "completed" {
		t.Fatalf("domain B intent = %+v err=%v, want pending authorized non-success", intentB, err)
	}
	if _, err := db.GetExecutionResult(ctx, "intent-b"); err == nil {
		t.Fatal("uncertain timeout produced a bound result")
	}
	var reqState, authState string
	if err := db.QueryRowContext(ctx, `SELECT state FROM gateway_requests WHERE intent_id='intent-b'`).Scan(&reqState); err != nil || reqState != "expected" {
		t.Fatalf("gateway request state = %q err=%v, want expected", reqState, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT state FROM gateway_authorizations WHERE intent_id='intent-b'`).Scan(&authState); err != nil || authState != "uncertain" {
		t.Fatalf("gateway authorization state = %q err=%v, want uncertain", authState, err)
	}
	var observed int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id='intent-b' AND state='observed'`).Scan(&observed); err != nil || observed != 0 {
		t.Fatalf("uncertain call observed as success: %d err=%v", observed, err)
	}
	snap, err := ledger.Snapshot(ctx, campaignID)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Calls) != 1 {
		t.Fatalf("campaign calls = %+v, want one", snap.Calls)
	}
	call := snap.Calls[0]
	if call.RunID != "run-b" || call.State != campaign.CallUnknown || call.Provenance != campaign.ProvenanceUnknown || call.CostUSD != nil || call.ReservedUSD != 0.1 {
		t.Fatalf("uncertain call not preserved: %+v", call)
	}
	if snap.Usage.Unknown != 1 || snap.Usage.Observed != 0 || snap.Usage.ReservedUSD != 0.1 || snap.Usage.CostUSD != 0 || snap.Usage.Provenance != campaign.ProvenanceUnknown {
		t.Fatalf("campaign usage = %+v, want unknown with reservation", snap.Usage)
	}
	if err := ledger.ReserveCall(ctx, campaignID, "run-b", "call-after-timeout", "m", 0.01); !errors.Is(err, campaign.ErrCostUnknown) {
		t.Fatalf("unknown call did not block blind replay: %v", err)
	}
	if _, _, err := pipelineB.Execute(ctx, admission.Request{IntentID: "intent-b-retry", RunID: "run-b", Workspace: sourceB, Baseline: baseB}, opencode.RunConfig{}, []workspace.CandidateChange{{Path: "app.txt"}}, ""); err == nil {
		t.Fatal("replay after uncertain timeout was admitted")
	}
	var retries int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_intents WHERE id='intent-b-retry'`).Scan(&retries); err != nil || retries != 0 {
		t.Fatalf("replay created intent rows: %d err=%v", retries, err)
	}
	var completed int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM events WHERE run_id='run-b' AND type='run.completed'`).Scan(&completed); err != nil || completed != 0 {
		t.Fatalf("timed-out domain reported completion: %d err=%v", completed, err)
	}
}
