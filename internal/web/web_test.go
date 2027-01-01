package web_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/web"
)

const testToken = "test-token-123"

func testConfig() contracts.Config {
	return contracts.Config{
		Version: 1,
		OpenCode: contracts.OpenCodeConfig{
			Executable: "fake", Timeout: contracts.Duration(time.Minute),
			MaxOutputBytes: 1 << 20, EnvAllowlist: []string{"PATH"},
		},
		Web: contracts.WebConfig{
			Bind: "127.0.0.1", Port: 0, RequireAuthForMutations: true,
		},
		Storage: contracts.StorageConfig{Path: ".vibe/state.db"},
	}
}

func seedDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Open(t.TempDir()+"/state.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano)
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion}
	if err := db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "r1", "awaiting_plan_approval", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "r1", 1, plan); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, "r1", "awaiting_plan_approval", "pv-1", ""); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "r1", "pv-1", "pending", []contracts.PlanTask{
			{ID: "t1", Title: "T", RequirementIDs: []string{}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"f"}, Verification: []string{"v"}},
		}); err != nil {
			return err
		}
		if err := db.CreateApproval(ctx, conn, storage.Approval{
			ID: "ap-1", RunID: "r1", Kind: "plan_approval",
			Payload: `{"plan_version_id":"pv-1"}`, Risk: "scope", ExpiresAt: future,
		}); err != nil {
			return err
		}
		for i := 0; i < 3; i++ {
			if err := db.AppendEvent(ctx, conn, "r1", "", "run.note", "test", `{}`, "corr"); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return db
}

func startServer(t *testing.T, db *storage.DB, token string) string {
	t.Helper()
	return startServerAt(t, db, token, t.TempDir())
}

func startServerAt(t *testing.T, db *storage.DB, token, workspace string) string {
	t.Helper()
	srv, err := web.NewServerLegacyForTest(db, testConfig(), workspace, token, nil)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Serve(ctx, ln) }()
	return "http://" + ln.Addr().String()
}

func TestWebRejectsUnisolatedAgentEntrypoints(t *testing.T) {
	ws := t.TempDir()
	db := seedDB(t)
	srv, err := web.NewServer(db, testConfig(), ws, testToken, nil)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Serve(ctx, ln) }()
	base := "http://" + ln.Addr().String()
	for _, tc := range []struct {
		path string
		body map[string]string
	}{
		{"/api/v1/runs", map[string]string{"run_id": "r", "prd_markdown": "# PRD"}},
		{"/api/v1/runs/r1/run", nil},
		{"/api/v1/runs/r1/resume", map[string]string{"actor": "owner"}},
		{"/api/v1/prd/convert", map[string]string{"prd_markdown": "# PRD"}},
	} {
		code, body := do(t, "POST", base+tc.path, testToken, "", tc.body)
		if code != http.StatusServiceUnavailable || !strings.Contains(string(body), "isolation unavailable") {
			t.Fatalf("route %s: %d %s", tc.path, code, body)
		}
	}
	if _, err := db.GetRun(context.Background(), db, "r"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("rejected planner mutated durable state: %v", err)
	}
}

func TestCreateRunRejectsUnsafeID(t *testing.T) {
	t.Parallel()
	workspace := t.TempDir()
	if err := os.MkdirAll(filepath.Join(workspace, ".vibe", "runs"), 0o700); err != nil {
		t.Fatal(err)
	}
	base := startServerAt(t, seedDB(t), testToken, workspace)
	ids := []string{"../../../escape", "a/b"}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(workspace, ".vibe", "runs", "redirect")); err == nil {
		ids = append(ids, "redirect")
	}
	for _, id := range ids {
		code, data := do(t, "POST", base+"/api/v1/runs", testToken, "",
			map[string]string{"run_id": id, "prd_markdown": "FR-01: test"})
		if code != http.StatusBadRequest {
			t.Errorf("run id %q: expected 400, got %d: %s", id, code, data)
		}
	}
	if _, err := os.Stat(filepath.Join(outside, "prd.md")); !os.IsNotExist(err) {
		t.Fatalf("symlinked run wrote outside workspace: %v", err)
	}
}

func do(t *testing.T, method, url, token, origin string, body any) (int, []byte) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rdr = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, url, rdr)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, data
}

func TestHealthAndUI(t *testing.T) {
	t.Parallel()
	base := startServer(t, seedDB(t), testToken)
	if code, data := do(t, "GET", base+"/healthz", "", "", nil); code != 200 || !strings.Contains(string(data), `"ok":true`) {
		t.Fatalf("healthz: %d %s", code, data)
	}
	code, data := do(t, "GET", base+"/", "", "", nil)
	if code != 200 || !strings.Contains(string(data), `id="btn-create-run"`) {
		t.Fatalf("index: %d", code)
	}
	for _, asset := range []string{"/app.js", "/style.css"} {
		if code, _ := do(t, "GET", base+asset, "", "", nil); code != 200 {
			t.Fatalf("%s: %d", asset, code)
		}
	}
	if code, _ := do(t, "GET", base+"/nope", "", "", nil); code != http.StatusNotFound {
		t.Fatalf("unknown route: %d", code)
	}
}

func TestNoCDN(t *testing.T) {
	t.Parallel()
	base := startServer(t, seedDB(t), testToken)
	_, data := do(t, "GET", base+"/", "", "", nil)
	for _, marker := range []string{"cdn.", "http://", "https://", "src=\"//"} {
		if strings.Contains(string(data), marker) {
			t.Fatalf("UI must be self-contained, found %q", marker)
		}
	}
	_, js := do(t, "GET", base+"/app.js", "", "", nil)
	if strings.Contains(string(js), "http://") || strings.Contains(string(js), "https://") {
		t.Fatal("app.js must not reference external URLs")
	}
}

func TestAuthAndOrigin(t *testing.T) {
	t.Parallel()
	base := startServer(t, seedDB(t), testToken)
	pause := map[string]any{"reason": "x"}
	if code, _ := do(t, "POST", base+"/api/v1/runs/r1/pause", "", "", pause); code != http.StatusUnauthorized {
		t.Fatalf("missing token: %d", code)
	}
	if code, _ := do(t, "POST", base+"/api/v1/runs/r1/pause", "wrong", "", pause); code != http.StatusUnauthorized {
		t.Fatalf("wrong token: %d", code)
	}
	if code, _ := do(t, "POST", base+"/api/v1/runs/r1/pause", testToken, "https://evil.example", pause); code != http.StatusForbidden {
		t.Fatalf("cross-origin: %d", code)
	}
	// Reads stay public on loopback.
	if code, _ := do(t, "GET", base+"/api/v1/runs", "", "", nil); code != 200 {
		t.Fatalf("reads must stay public: %d", code)
	}
}

func TestArtifactEndpoint(t *testing.T) {
	t.Parallel()
	workspace := t.TempDir()
	db := seedDB(t)
	prompts := filepath.Join(workspace, ".vibe", "runs", "r1", "prompts")
	if err := os.MkdirAll(prompts, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prompts, "plan.md"), []byte("PROMPT-BODY"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, ".vibe", "runs", "r1", "prd.md"), []byte("| FR-01 |"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prompts, "task-t1-1.md"), []byte("DEV-PROMPT"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prompts, "review-t1-1-r.md"), []byte("REVIEW-PROMPT"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := startServerAt(t, db, testToken, workspace)
	if code, body := do(t, "GET", base+"/api/v1/runs/r1/artifact?name=plan", "", "", nil); code != 200 {
		t.Fatalf("plan artifact: %d", code)
	} else if !strings.Contains(string(body), "PROMPT-BODY") {
		t.Fatalf("plan artifact must carry the prompt: %s", body)
	}
	if code, body := do(t, "GET", base+"/api/v1/runs/r1/artifact?name=developer", "", "", nil); code != 200 {
		t.Fatalf("developer artifact: %d", code)
	} else if !strings.Contains(string(body), "DEV-PROMPT") {
		t.Fatalf("developer artifact must carry the latest task prompt: %s", body)
	}
	if code, body := do(t, "GET", base+"/api/v1/runs/r1/artifact?name=review", "", "", nil); code != 200 {
		t.Fatalf("review artifact: %d", code)
	} else if !strings.Contains(string(body), "REVIEW-PROMPT") {
		t.Fatalf("review artifact must carry the latest review prompt: %s", body)
	}
	if code, _ := do(t, "GET", base+"/api/v1/runs/r1/artifact?name=bogus", "", "", nil); code != http.StatusBadRequest {
		t.Fatalf("unknown artifact: %d", code)
	}
	if code, body := do(t, "GET", base+"/api/v1/runs/r1/artifact?name=result", "", "", nil); code != http.StatusNotFound {
		t.Fatalf("absent result: %d", code)
	} else if !strings.Contains(string(body), "artifact not available") || strings.Contains(string(body), workspace) {
		t.Fatalf("missing artifact must be a stable message without paths: %s", body)
	}
	if code, _ := do(t, "GET", base+"/api/v1/runs/nope/artifact?name=plan", "", "", nil); code != http.StatusNotFound {
		t.Fatalf("absent run: %d", code)
	}
	// No path traversal: only the enum resolves.
	if code, _ := do(t, "GET", base+"/api/v1/runs/r1/artifact?name=..%2F..%2Fetc", "", "", nil); code != http.StatusBadRequest {
		t.Fatalf("path traversal: %d", code)
	}
	// A read must not materialize state: a run row without a run dir
	// stays absent instead of being created by the GET.
	if err := db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, "r2", "created", "h", "p")
	}); err != nil {
		t.Fatal(err)
	}
	if code, _ := do(t, "GET", base+"/api/v1/runs/r2/artifact?name=plan", "", "", nil); code != http.StatusNotFound {
		t.Fatalf("absent run dir: %d", code)
	}
	if _, err := os.Stat(filepath.Join(workspace, ".vibe", "runs", "r2")); !os.IsNotExist(err) {
		t.Fatalf("artifact GET must not create the run dir: %v", err)
	}
}

func TestAuthProbe(t *testing.T) {
	t.Parallel()
	base := startServer(t, seedDB(t), testToken)
	if code, _ := do(t, "GET", base+"/api/v1/auth", "", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("missing token: %d", code)
	}
	if code, _ := do(t, "GET", base+"/api/v1/auth", "wrong", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("wrong token: %d", code)
	}
	if code, body := do(t, "GET", base+"/api/v1/auth", testToken, "", nil); code != 200 {
		t.Fatalf("valid token: %d", code)
	} else if !strings.Contains(string(body), `"ok":true`) {
		t.Fatalf("auth probe must confirm the token: %s", body)
	}
}

func TestServerRequiresToken(t *testing.T) {
	t.Parallel()
	db := seedDB(t)
	if _, err := web.NewServer(db, testConfig(), t.TempDir(), "", nil); err == nil {
		t.Fatal("server without token must fail closed")
	}
}

func TestPlanApprovalFlow(t *testing.T) {
	t.Parallel()
	base := startServer(t, seedDB(t), testToken)
	code, data := do(t, "GET", base+"/api/v1/runs", testToken, "", nil)
	if code != 200 || !strings.Contains(string(data), "r1") {
		t.Fatalf("runs: %d %s", code, data)
	}
	decide := map[string]any{"decision": "approve", "reason": "lgtm", "actor": "web"}
	code, _ = do(t, "POST", base+"/api/v1/approvals/ap-1/decision", testToken, "", decide)
	if code != 200 {
		t.Fatalf("decide: %d", code)
	}
	code, data = do(t, "GET", base+"/api/v1/runs/r1", "", "", nil)
	if code != 200 || !strings.Contains(string(data), `"status":"ready"`) {
		t.Fatalf("run should be ready: %d %s", code, data)
	}
}

func TestExpiredApprovalRefused(t *testing.T) {
	t.Parallel()
	db := seedDB(t)
	past := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano)
	err := db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		return db.CreateApproval(ctx, conn, storage.Approval{
			ID: "ap-old", RunID: "r1", Kind: "plan_approval",
			Payload: `{"plan_version_id":"pv-1"}`, Risk: "scope", ExpiresAt: past,
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	base := startServer(t, db, testToken)
	decide := map[string]any{"decision": "approve", "actor": "web"}
	if code, _ := do(t, "POST", base+"/api/v1/approvals/ap-old/decision", testToken, "", decide); code == 200 {
		t.Fatal("expired approval must be refused")
	}
}

func TestSkipFlow(t *testing.T) {
	t.Parallel()
	base := startServer(t, seedDB(t), testToken)
	code, data := do(t, "POST", base+"/api/v1/runs/r1/skip", testToken, "",
		map[string]any{"task_id": "t1", "risk": "low", "reason": "defer"})
	if code != http.StatusAccepted {
		t.Fatalf("skip request: %d %s", code, data)
	}
	var created map[string]string
	if err := json.Unmarshal(data, &created); err != nil || created["approval"] == "" {
		t.Fatalf("skip response: %v %s", err, data)
	}
	decide := map[string]any{"decision": "approve", "actor": "web"}
	code, _ = do(t, "POST", base+"/api/v1/approvals/"+created["approval"]+"/decision", testToken, "", decide)
	if code != 200 {
		t.Fatalf("skip decide: %d", code)
	}
	code, data = do(t, "GET", base+"/api/v1/runs/r1/tasks", "", "", nil)
	if code != 200 || !strings.Contains(string(data), `"status":"skipped"`) {
		t.Fatalf("task should be skipped: %d %s", code, data)
	}
}

func TestEventsAndStream(t *testing.T) {
	t.Parallel()
	base := startServer(t, seedDB(t), testToken)
	code, data := do(t, "GET", base+"/api/v1/runs/r1/events?limit=2", "", "", nil)
	if code != 200 {
		t.Fatalf("events: %d", code)
	}
	var events []map[string]any
	if err := json.Unmarshal(data, &events); err != nil || len(events) != 2 {
		t.Fatalf("events: %v %s", err, data)
	}
	if _, ok := events[0]["id"].(float64); !ok || events[0]["type"] != "run.note" || events[0]["payload_json"] != "{}" {
		t.Fatalf("event JSON does not match dashboard contract: %s", data)
	}
	// SSE tail: first data frame arrives within the poll interval.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", base+"/api/v1/runs/r1/events/stream?after=0", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type: %q", ct)
	}
	buf := make([]byte, 0, 4096)
	tmp := make([]byte, 512)
	for !strings.Contains(string(buf), "\n\n") {
		n, err := res.Body.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
		}
		if err != nil {
			t.Fatalf("stream: %v", err)
		}
	}
	if !strings.Contains(string(buf), "run.note") {
		t.Fatalf("stream must replay audit events: %s", buf)
	}
	if strings.Contains(string(buf), "event:") || !strings.Contains(string(buf), `"id":`) {
		t.Fatalf("stream must deliver default message events with dashboard JSON: %s", buf)
	}
}

func TestStreamResumesBeyondFirstThousandEvents(t *testing.T) {
	t.Parallel()
	db := seedDB(t)
	if err := db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		for i := 0; i < 1000; i++ {
			if err := db.AppendEvent(ctx, conn, "r1", "", "run.note", "test", `{}`, "corr"); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	base := startServer(t, db, testToken)
	code, data := do(t, "GET", base+"/api/v1/runs/r1/events?after=1000", "", "", nil)
	if code != http.StatusOK || !strings.Contains(string(data), `"id":1001`) {
		t.Fatalf("cursor query missed later events: %d %s", code, data)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", base+"/api/v1/runs/r1/events/stream?after=1000", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("stream did not resume after event 1000: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	line, err := bufio.NewReader(res.Body).ReadString('\n')
	if err != nil || line != "id: 1001\n" {
		t.Fatalf("stream missed event 1001: %v %q", err, line)
	}
}

func TestPauseResumeAPI(t *testing.T) {
	t.Parallel()
	db := seedDB(t)
	if err := db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		return db.UpdateRun(ctx, conn, "r1", "running", "pv-1", "")
	}); err != nil {
		t.Fatal(err)
	}
	base := startServer(t, db, testToken)
	if code, _ := do(t, "POST", base+"/api/v1/runs/r1/pause", testToken, "", map[string]any{"reason": "ui"}); code != 200 {
		t.Fatalf("pause: %d", code)
	}
	if code, data := do(t, "GET", base+"/api/v1/runs/r1", "", "", nil); code != 200 || !strings.Contains(string(data), `"status":"paused"`) {
		t.Fatalf("paused: %d %s", code, data)
	}
	if code, _ := do(t, "POST", base+"/api/v1/runs/r1/resume", testToken, "", nil); code != 200 {
		t.Fatalf("resume: %d", code)
	}
}

func TestReportEndpoint(t *testing.T) {
	t.Parallel()
	base := startServer(t, seedDB(t), testToken)
	code, data := do(t, "GET", base+"/api/v1/runs/r1/report", "", "", nil)
	if code != 200 {
		t.Fatalf("report: %d", code)
	}
	var rep map[string]any
	if err := json.Unmarshal(data, &rep); err != nil || rep["run_id"] != "r1" {
		t.Fatalf("report: %v %s", err, data)
	}
	// Unknown runs fail closed with 404, never an empty 200.
	if code, _ := do(t, "GET", base+"/api/v1/runs/nope/report", "", "", nil); code != http.StatusNotFound {
		t.Fatalf("unknown run report: expected 404, got %d", code)
	}
}

func TestMethodMismatch(t *testing.T) {
	t.Parallel()
	base := startServer(t, seedDB(t), testToken)
	if code, _ := do(t, "DELETE", base+"/api/v1/runs", testToken, "", nil); code != http.StatusMethodNotAllowed {
		t.Fatalf("method mismatch: %d", code)
	}
}

func TestHoldAPI(t *testing.T) {
	t.Parallel()
	db := seedDB(t)
	if err := db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		return db.UpdateRun(ctx, conn, "r1", "running", "pv-1", "")
	}); err != nil {
		t.Fatal(err)
	}
	base := startServer(t, db, testToken)
	if code, _ := do(t, "POST", base+"/api/v1/runs/r1/hold", testToken, "", map[string]any{"reason": "ui"}); code != 200 {
		t.Fatalf("hold: %d", code)
	}
	if code, data := do(t, "GET", base+"/api/v1/runs/r1", "", "", nil); code != 200 || !strings.Contains(string(data), `"status":"awaiting_human"`) {
		t.Fatalf("awaiting_human: %d %s", code, data)
	}
	if code, _ := do(t, "POST", base+"/api/v1/runs/r1/hold", "", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("hold without token: %d", code)
	}
}

// The create-run endpoint fails closed: empty input is rejected before
// any planner runs, and a broken CLI surfaces as a gateway error,
// never as a silently accepted run.
func TestCreateRunRejectsEmptyPRDAndBrokenCLI(t *testing.T) {
	t.Parallel()
	workspace := t.TempDir()
	if err := os.MkdirAll(filepath.Join(workspace, ".vibe", "runs"), 0o700); err != nil {
		t.Fatal(err)
	}
	base := startServerAt(t, seedDB(t), testToken, workspace)
	if code, data := do(t, "POST", base+"/api/v1/runs", testToken, "",
		map[string]string{"run_id": "r2", "prd_markdown": ""}); code != http.StatusBadRequest {
		t.Errorf("empty PRD: expected 400, got %d: %s", code, data)
	}
	broken := testConfig()
	broken.OpenCode.Executable = "definitely-not-a-binary"
	srv, err := web.NewServerLegacyForTest(seedDB(t), broken, workspace, testToken, nil)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Serve(ctx, ln) }()
	brokenBase := "http://" + ln.Addr().String()
	if code, data := do(t, "POST", brokenBase+"/api/v1/runs", testToken, "",
		map[string]string{"run_id": "r3", "prd_markdown": "FR-01: test"}); code != http.StatusBadGateway {
		t.Errorf("broken CLI: expected 502, got %d: %s", code, data)
	}
}

func TestDoctorEndpoint(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("hermetic shell stub not available on Windows")
	}
	checksOf := func(base string) map[string]map[string]any {
		t.Helper()
		code, data := do(t, "GET", base+"/api/v1/doctor", "", "", nil)
		if code != http.StatusOK {
			t.Fatalf("doctor: expected 200, got %d: %s", code, data)
		}
		var checks []map[string]any
		if err := json.Unmarshal(data, &checks); err != nil {
			t.Fatalf("doctor: %v %s", err, data)
		}
		byName := map[string]map[string]any{}
		for _, c := range checks {
			byName[c["name"].(string)] = c
		}
		return byName
	}

	// The stock test config points at a missing CLI: the probe check
	// must report the failure instead of the endpoint failing.
	broken := checksOf(startServer(t, seedDB(t), testToken))
	for _, name := range []string{"config", "opencode", "repo", "state"} {
		if _, ok := broken[name]; !ok {
			t.Fatalf("doctor: missing %q check: %v", name, broken)
		}
	}
	if broken["opencode"]["ok"] == true {
		t.Fatalf("doctor: missing CLI must not probe ok: %v", broken["opencode"])
	}

	// A stub CLI printing a supported version turns the probe green.
	workspace := t.TempDir()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	if out, err := exec.Command("git", "init", "-q", workspace).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	stub := filepath.Join(workspace, "opencode-stub")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\necho 1.18.34\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig()
	cfg.OpenCode.Executable = stub
	srv, err := web.NewServerLegacyForTest(seedDB(t), cfg, workspace, testToken, nil)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Serve(ctx, ln) }()
	working := checksOf("http://" + ln.Addr().String())
	if working["opencode"]["ok"] != true {
		t.Fatalf("doctor: stub CLI 1.18.34 must probe ok: %v", working["opencode"])
	}
	for _, name := range []string{"config", "repo", "state"} {
		if working[name]["ok"] != true {
			t.Fatalf("doctor: %s must be ok: %v", name, working[name])
		}
	}
}

func TestRunFilesEndpoint(t *testing.T) {
	t.Parallel()
	workspace := t.TempDir()
	db := seedDB(t)
	ctx := context.Background()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "rf", "ready", "h", "p"); err != nil {
			return err
		}
		plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion}
		if err := db.CreatePlanVersion(ctx, conn, "pv-f", "rf", 1, plan); err != nil {
			return err
		}
		if err := db.UpdateRun(ctx, conn, "rf", "ready", "pv-f", ""); err != nil {
			return err
		}
		return db.CreateTasks(ctx, conn, "rf", "pv-f", "pending", []contracts.PlanTask{{
			ID: "tf1", Title: "T", RequirementIDs: []string{"FR-01"},
			AcceptanceCriteria: []string{"a"}, Verification: []string{"go version"},
			ExpectedFiles: []string{"greeting.txt", "missing.txt", "bin.dat", "../escape.txt"},
		}})
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "greeting.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "bin.dat"), []byte("ab\x00cd"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := startServerAt(t, db, testToken, workspace)
	code, body := do(t, "GET", base+"/api/v1/runs/rf/files", "", "", nil)
	if code != 200 {
		t.Fatalf("files: %d %s", code, body)
	}
	var out struct {
		Files []struct {
			Path    string `json:"path"`
			Content string `json:"content"`
			Binary  bool   `json:"binary"`
		} `json:"files"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("decode: %v %s", err, body)
	}
	byPath := map[string]string{}
	binary := map[string]bool{}
	for _, f := range out.Files {
		byPath[f.Path] = f.Content
		binary[f.Path] = f.Binary
	}
	if byPath["greeting.txt"] != "hello\n" {
		t.Fatalf("greeting.txt content: %q", byPath["greeting.txt"])
	}
	if !binary["bin.dat"] || byPath["bin.dat"] != "" {
		t.Fatalf("bin.dat must be flagged binary with no content: %+v", out.Files)
	}
	if _, ok := byPath["missing.txt"]; ok {
		t.Fatal("missing expected file must not be listed")
	}
	if _, ok := byPath["../escape.txt"]; ok {
		t.Fatal("path outside the workspace must never be served")
	}
	if code, _ := do(t, "GET", base+"/api/v1/runs/nope/files", "", "", nil); code != http.StatusNotFound {
		t.Fatalf("missing run: %d", code)
	}
}

// buildFakeCLI compiles the hermetic fake OpenCode CLI for web tests.
func buildFakeCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakecli")
	cmd := exec.Command("go", "build", "-o", bin, "./internal/opencode/testdata/fakecli")
	cmd.Dir = filepath.Join("..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fakecli: %v\n%s", err, out)
	}
	return bin
}

func convertConfig(fake string) contracts.Config {
	cfg := testConfig()
	cfg.OpenCode.Executable = fake
	cfg.OpenCode.EnvAllowlist = []string{"PATH", "HOME", "TMPDIR", "LANG", "FAKECLI_*"}
	cfg.Agents = contracts.AgentsConfig{
		Architect: contracts.AgentConfig{Name: "architect", Model: "m/x", ReadOnly: true},
		Developer: contracts.AgentConfig{Name: "developer", Model: "m/y"},
		Reviewer:  contracts.ReviewerConfig{AgentConfig: contracts.AgentConfig{Name: "code-reviewer", Model: "m/r", ReadOnly: true}},
	}
	return cfg
}

func startConvertServer(t *testing.T, cfg contracts.Config, workspace string) string {
	t.Helper()
	srv, err := web.NewServerLegacyForTest(seedDB(t), cfg, workspace, testToken, nil)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Serve(ctx, ln) }()
	return "http://" + ln.Addr().String()
}

func convertWorkspace(t *testing.T) string {
	t.Helper()
	workspace := t.TempDir()
	agentsDir := filepath.Join(workspace, ".opencode", "agents")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentsDir, "prd-converter.md"), []byte("---\nmode: primary\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return workspace
}

func waitConvertDone(t *testing.T, base, token, id string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		code, body := do(t, "GET", base+"/api/v1/prd/convert/"+id, token, "", nil)
		if code != 200 {
			t.Fatalf("snapshot: %d %s", code, body)
		}
		var snap map[string]any
		if err := json.Unmarshal(body, &snap); err != nil {
			t.Fatalf("decode snapshot: %v %s", err, body)
		}
		if snap["status"] != prdJobRunningName() {
			return snap
		}
		if time.Now().After(deadline) {
			t.Fatalf("conversion %s still running after 60s", id)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func prdJobRunningName() string { return "running" }

func startConvertJob(t *testing.T, base, token, prd string) string {
	t.Helper()
	code, body := do(t, "POST", base+"/api/v1/prd/convert", token, "", map[string]string{"prd_markdown": prd})
	if code != http.StatusAccepted {
		t.Fatalf("start conversion: %d %s", code, body)
	}
	var started struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(body, &started); err != nil || started.ID == "" || started.Status != "running" {
		t.Fatalf("bad 202: %v %s", err, body)
	}
	return started.ID
}

func TestConvertPRDEndpoint(t *testing.T) {
	// No t.Parallel: t.Setenv drives the fake CLI's answer.
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not installed")
	}
	fake := buildFakeCLI(t)
	workspace := convertWorkspace(t)

	// Auth is mandatory: the call spends a model call.
	base := startConvertServer(t, convertConfig(fake), workspace)
	if code, _ := do(t, "POST", base+"/api/v1/prd/convert", "", "", map[string]string{"prd_markdown": "# x"}); code != http.StatusUnauthorized {
		t.Fatalf("missing token: %d", code)
	}

	// A valid conversion runs detached: POST returns 202 at once and the
	// snapshot flips to done with the document and the fallback flag.
	t.Setenv("FAKECLI_MODE", "tool")
	t.Setenv("FAKECLI_TEXT", "| FR-01 | P0 | Add greeting.txt | exists |\n")
	base = startConvertServer(t, convertConfig(fake), workspace)
	id := startConvertJob(t, base, testToken, "# Raw\n\nWe need a greeter.\n")
	snap := waitConvertDone(t, base, testToken, id)
	if snap["status"] != "done" {
		t.Fatalf("job failed: %+v", snap)
	}
	if md, _ := snap["markdown"].(string); !strings.Contains(md, "| FR-01 |") {
		t.Fatalf("no converted document: %+v", snap)
	}
	if reqs, _ := snap["requirements"].([]any); len(reqs) != 1 {
		t.Fatalf("requirements: %+v", snap)
	}
	if snap["fallback"] != true || snap["model"] != "m/x" {
		t.Fatalf("selection: %+v", snap)
	}

	// The buffered log carries the converter's tool and text activity.
	code, body := do(t, "GET", base+"/api/v1/prd/convert/"+id+"/events", testToken, "", nil)
	if code != 200 {
		t.Fatalf("events: %d %s", code, body)
	}
	var events []map[string]any
	if err := json.Unmarshal(body, &events); err != nil || len(events) == 0 {
		t.Fatalf("decode events: %v %s", err, body)
	}
	seen := map[string]bool{}
	for _, e := range events {
		seen[e["type"].(string)] = true
		if _, ok := e["payload_json"].(string); !ok {
			t.Fatalf("event without payload_json: %+v", e)
		}
	}
	if !seen["agent.tool"] || !seen["agent.text"] {
		t.Fatalf("log must show tool and text activity: %v", seen)
	}

	// An invalid answer becomes a failed job with the raw text, never a
	// document the UI could submit as a plan.
	t.Setenv("FAKECLI_MODE", "ok")
	t.Setenv("FAKECLI_TEXT", "# Raw\n\nprose only\n")
	base = startConvertServer(t, convertConfig(fake), workspace)
	id = startConvertJob(t, base, testToken, "# Raw")
	snap = waitConvertDone(t, base, testToken, id)
	if snap["status"] != "failed" {
		t.Fatalf("invalid conversion must fail: %+v", snap)
	}
	if errMsg, _ := snap["error"].(string); errMsg == "" {
		t.Fatalf("failed job needs an error: %+v", snap)
	}

	// Unknown jobs are 404 on every endpoint.
	for _, path := range []string{"", "/events", "/events/stream"} {
		if code, _ := do(t, "GET", base+"/api/v1/prd/convert/nope"+path, testToken, "", nil); code != http.StatusNotFound {
			t.Fatalf("GET %s: %d, want 404", path, code)
		}
	}
}

func TestDashboardLoopbackHost(t *testing.T) {
	base := startServer(t, seedDB(t), testToken)
	_, port, err := net.SplitHostPort(strings.TrimPrefix(base, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 2 * time.Second}
	check := func(host, path string, want int) {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, base+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = host
		req.Header.Set("X-Forwarded-Host", "localhost:"+port)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if err := resp.Body.Close(); err != nil {
			t.Error(err)
		}
		if resp.StatusCode != want {
			t.Errorf("Host %q %s: got %d want %d", host, path, resp.StatusCode, want)
		}
	}
	for _, host := range []string{"127.0.0.1", "localhost", "LOCALHOST", "[::1]"} {
		check(host+":"+port, "/healthz", http.StatusOK)
	}
	for _, path := range []string{
		"/",
		"/v2",
		"/healthz",
		"/api/v1/runs",
		"/api/v1/runs/missing/changes",
		"/api/v1/runs/missing/artifact?name=prd",
		"/api/v1/runs/missing/events/stream",
		"/api/v1/prd/convert/missing/events/stream",
	} {
		check("external.invalid:"+port, path, http.StatusForbidden)
	}
	for _, host := range []string{
		"localhost.example:" + port, "127.0.0.1.example:" + port, "[::ffff:127.0.0.1]:" + port, "[::1]:65536",
		"localhost:0",
		"localhost:1",
		"127.0.0.2:" + port, "localhost",
	} {
		check(host, "/healthz", http.StatusForbidden)
	}
}
