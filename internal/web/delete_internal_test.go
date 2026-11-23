package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func deleteReq(t *testing.T, srv *Server, method, target, token string) (int, []byte) {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.mux.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func seedBlockedRun(t *testing.T, db *storage.DB, runID string) {
	t.Helper()
	err := db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, runID, string(orchestrator.RunBlocked), "h", ".vibe/runs/"+runID+"/prd.md")
	})
	if err != nil {
		t.Fatal(err)
	}
}

func seedRunArtifact(t *testing.T, workspace, runID string) string {
	t.Helper()
	dir := filepath.Join(workspace, ".vibe", "runs", runID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "prd.md"), []byte("# "+runID), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestHandleDeleteRun(t *testing.T) {
	t.Parallel()
	db := testDB(t)
	srv, ws := testServer(t, db)
	seedBlockedRun(t, db, "r1")
	dir := seedRunArtifact(t, ws, "r1")

	code, body := deleteReq(t, srv, http.MethodDelete, "/api/v1/runs/r1", "tok")
	if code != http.StatusOK {
		t.Fatalf("delete: %d %s", code, body)
	}
	var res struct {
		OK               bool   `json:"ok"`
		RunID            string `json:"run_id"`
		Status           string `json:"status"`
		ArtifactsRemoved bool   `json:"artifacts_removed"`
		Warning          string `json:"artifacts_warning"`
	}
	if err := json.Unmarshal(body, &res); err != nil || !res.OK || res.RunID != "r1" || !res.ArtifactsRemoved || res.Warning != "" {
		t.Fatalf("unexpected result: %v %s", err, body)
	}
	if code, _ := deleteReq(t, srv, http.MethodGet, "/api/v1/runs/r1", "tok"); code != http.StatusNotFound {
		t.Fatalf("run must be gone: %d", code)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("artifact dir must be gone: %v", err)
	}
}

func TestHandleDeleteRunNotFound(t *testing.T) {
	t.Parallel()
	db := testDB(t)
	srv, _ := testServer(t, db)
	if code, body := deleteReq(t, srv, http.MethodDelete, "/api/v1/runs/nope", "tok"); code != http.StatusNotFound {
		t.Fatalf("missing run: %d %s", code, body)
	}
}

func TestHandleDeleteRunBadID(t *testing.T) {
	t.Parallel()
	db := testDB(t)
	srv, _ := testServer(t, db)
	if code, body := deleteReq(t, srv, http.MethodDelete, `/api/v1/runs/a\b`, "tok"); code != http.StatusBadRequest {
		t.Fatalf("bad id: %d %s", code, body)
	}
}

func TestHandleDeleteRunUnauthorized(t *testing.T) {
	t.Parallel()
	db := testDB(t)
	srv, _ := testServer(t, db)
	if code, _ := deleteReq(t, srv, http.MethodDelete, "/api/v1/runs/r1", ""); code != http.StatusUnauthorized {
		t.Fatalf("missing token: %d", code)
	}
}

// TestHandleDeleteRunRejectsActiveLoop pins the guard the file lock
// cannot provide: the lock is re-entrant in-process, so a
// dashboard-started loop must be refused by the loop manager.
func TestHandleDeleteRunRejectsActiveLoop(t *testing.T) {
	db := testDB(t)
	srv, _ := testServer(t, db)
	seedReadyRun(t, db, "r1")
	release := make(chan struct{})
	srv.runLoop = func(ctx context.Context, runID string) error {
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	post := func() int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/runs/r1/run", nil)
		req.Header.Set("Authorization", "Bearer tok")
		rec := httptest.NewRecorder()
		srv.mux.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := post(); code != http.StatusAccepted {
		t.Fatalf("start: %d", code)
	}
	if code, body := deleteReq(t, srv, http.MethodDelete, "/api/v1/runs/r1", "tok"); code != http.StatusConflict {
		close(release)
		t.Fatalf("active loop: %d %s, want 409", code, body)
	}
	close(release)
	if code, _ := deleteReq(t, srv, http.MethodGet, "/api/v1/runs/r1", "tok"); code != http.StatusOK {
		t.Fatalf("refused run must survive: %d", code)
	}
}

func TestHandleDeleteRunMapsBusy(t *testing.T) {
	t.Parallel()
	db := testDB(t)
	srv, _ := testServer(t, db)
	seedBlockedRun(t, db, "r1")
	srv.deleteRun = func(ctx context.Context, req orchestrator.DeleteRunRequest) (orchestrator.DeleteRunResult, error) {
		return orchestrator.DeleteRunResult{}, fmt.Errorf("engine busy: %w", orchestrator.ErrRunBusy)
	}
	if code, body := deleteReq(t, srv, http.MethodDelete, "/api/v1/runs/r1", "tok"); code != http.StatusConflict {
		t.Fatalf("busy engine: %d %s, want 409", code, body)
	}
}

func TestHandleDeleteRunMapsNotFound(t *testing.T) {
	t.Parallel()
	db := testDB(t)
	srv, _ := testServer(t, db)
	srv.deleteRun = func(ctx context.Context, req orchestrator.DeleteRunRequest) (orchestrator.DeleteRunResult, error) {
		return orchestrator.DeleteRunResult{}, storage.ErrNotFound
	}
	if code, body := deleteReq(t, srv, http.MethodDelete, "/api/v1/runs/r1", "tok"); code != http.StatusNotFound {
		t.Fatalf("missing run: %d %s, want 404", code, body)
	}
}

func TestLoopManagerIsRunning(t *testing.T) {
	t.Parallel()
	m := newLoopManager()
	m.bind(context.Background())
	if m.isRunning("r1") {
		t.Fatal("nothing reserved yet")
	}
	release := make(chan struct{})
	defer close(release)
	block := func(ctx context.Context) error {
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := m.start("r1", block); err != nil {
		t.Fatal(err)
	}
	if !m.isRunning("r1") || m.isRunning("r2") {
		t.Fatal("isRunning must track the reserved id only")
	}
}
