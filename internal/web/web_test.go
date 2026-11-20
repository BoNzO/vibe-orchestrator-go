package web_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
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
	srv, err := web.NewServer(db, testConfig(), t.TempDir(), token, nil)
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
	if code != 200 || !strings.Contains(string(data), "Vibe runs") {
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
	for !strings.Contains(string(buf), "data:") {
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
}

func TestMethodMismatch(t *testing.T) {
	t.Parallel()
	base := startServer(t, seedDB(t), testToken)
	if code, _ := do(t, "DELETE", base+"/api/v1/runs", testToken, "", nil); code != http.StatusMethodNotAllowed {
		t.Fatalf("method mismatch: %d", code)
	}
}
