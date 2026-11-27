package web

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func seedReadyRun(t *testing.T, db *storage.DB, runID string) {
	t.Helper()
	ctx := context.Background()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, runID, string(orchestrator.RunReady), "h", "p"); err != nil {
			return err
		}
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: runID, MaxAttempts: 3, MaxReplans: 1, MaxWallSeconds: 3600})
	}); err != nil {
		t.Fatal(err)
	}
}

func testServer(t *testing.T, db *storage.DB) (*Server, string) {
	t.Helper()
	ws := t.TempDir()
	cfg := contracts.Config{
		Version: 1,
		OpenCode: contracts.OpenCodeConfig{
			Executable: "opencode", Timeout: contracts.Duration(time.Minute),
			MaxOutputBytes: 1 << 20, EnvAllowlist: []string{"PATH"},
		},
		Web: contracts.WebConfig{
			Bind: "127.0.0.1", Port: 0, RequireAuthForMutations: true,
		},
		Storage: contracts.StorageConfig{Path: ".vibe/state.db"},
	}
	srv, err := NewServer(db, cfg, ws, "tok", nil)
	if err != nil {
		t.Fatal(err)
	}
	srv.legacyTest = true
	return srv, ws
}

func testDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestLoopManagerStartsOnce(t *testing.T) {
	m := newLoopManager()
	m.bind(context.Background())
	release := make(chan struct{})
	started := make(chan struct{})
	block := func(ctx context.Context) error {
		close(started)
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := m.start("r1", block); err != nil {
		t.Fatalf("first start: %v", err)
	}
	<-started
	if err := m.start("r1", block); err != errLoopAlreadyRunning {
		t.Fatalf("second start: got %v, want already-running", err)
	}
	if n := m.active(); n != 1 {
		t.Fatalf("active = %d, want 1", n)
	}
	close(release)
	deadline := time.Now().Add(5 * time.Second)
	for m.active() != 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if n := m.active(); n != 0 {
		t.Fatalf("active = %d after release, want 0", n)
	}
}

func TestLoopManagerDrainsOnStop(t *testing.T) {
	m := newLoopManager()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m.bind(ctx)
	done := make(chan struct{}, 2)
	block := func(ctx context.Context) error {
		defer func() { done <- struct{}{} }()
		<-ctx.Done()
		return ctx.Err()
	}
	if err := m.start("r1", block); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := m.start("r2", block); err != nil {
		t.Fatalf("start: %v", err)
	}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		m.stopAll()
	}()
	select {
	case <-done:
		<-done
	case <-time.After(5 * time.Second):
		t.Fatal("loops did not observe cancellation")
	}
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("stopAll did not return")
	}
	if n := m.active(); n != 0 {
		t.Fatalf("active = %d after stop, want 0", n)
	}
	if err := m.start("r3", block); err != errServerStopping {
		t.Fatalf("start after stop: got %v, want stopping", err)
	}
}

func TestServeDrainsLoopWhenListenerCloses(t *testing.T) {
	db := testDB(t)
	srv, _ := testServer(t, db)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ctx, ln) }()

	release := make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	started := make(chan struct{})
	cancelled := make(chan struct{})
	if err := srv.loops.start("r1", func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		close(cancelled)
		<-release
		return ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-served:
		t.Fatalf("Serve returned while an engine loop was still active: %v", err)
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("listener closure did not cancel the engine loop")
	}
	select {
	case err := <-served:
		t.Fatalf("Serve returned before the cancelled loop drained: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	select {
	case err := <-served:
		if err == nil {
			t.Fatal("expected a listener close error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve did not return after the loop drained")
	}
}

func TestHandleStartRunRejectsSecondStart(t *testing.T) {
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
	post := func() (int, string) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/runs/r1/run", nil)
		req.Header.Set("Authorization", "Bearer tok")
		rec := httptest.NewRecorder()
		srv.mux.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	if code, _ := post(); code != http.StatusAccepted {
		t.Fatalf("first start: %d", code)
	}
	if code, _ := post(); code != http.StatusConflict {
		t.Fatalf("second start: %d, want 409", code)
	}
	close(release)
}

func TestHandleStartRunRejectsNonReady(t *testing.T) {
	db := testDB(t)
	srv, _ := testServer(t, db)
	ctx := context.Background()
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateRun(ctx, conn, "r2", string(orchestrator.RunBlocked), "h", "p")
	}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/runs/r2/run", nil)
	req.Header.Set("Authorization", "Bearer tok")
	rec := httptest.NewRecorder()
	srv.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("blocked run: %d, want 409", rec.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/v1/runs/nope/run", nil)
	req.Header.Set("Authorization", "Bearer tok")
	rec = httptest.NewRecorder()
	srv.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing run: %d, want 404", rec.Code)
	}
}

func TestHandleStartRunRequiresAuth(t *testing.T) {
	db := testDB(t)
	srv, _ := testServer(t, db)
	seedReadyRun(t, db, "r1")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/runs/r1/run", nil)
	rec := httptest.NewRecorder()
	srv.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token: %d, want 401", rec.Code)
	}
}

func TestFailedStartIsRecorded(t *testing.T) {
	db := testDB(t)
	srv, _ := testServer(t, db)
	seedReadyRun(t, db, "r1")
	// A loop that fails after starting must leave a visible trace:
	// without it the dashboard would show a started run and nothing else.
	if err := srv.failRunStart(context.Background(), "r1", "boom"); err == nil {
		t.Fatal("expected an error")
	}
	events, err := srv.db.ListEvents(context.Background(), srv.db, "r1", 10)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range events {
		if e.Type == "run.start_failed" && strings.Contains(e.Payload, "boom") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing run.start_failed event in %+v", events)
	}
}

func TestExecuteLoopProbeFailureIsRecorded(t *testing.T) {
	db := testDB(t)
	ws := t.TempDir()
	cfg := contracts.Config{
		Version: 1,
		OpenCode: contracts.OpenCodeConfig{
			Executable: "no-such-opencode-binary", Timeout: contracts.Duration(time.Minute),
			MaxOutputBytes: 1 << 20, EnvAllowlist: []string{"PATH"},
		},
		Web: contracts.WebConfig{
			Bind: "127.0.0.1", Port: 0, RequireAuthForMutations: true,
		},
		Storage: contracts.StorageConfig{Path: ".vibe/state.db"},
	}
	srv, err := NewServer(db, cfg, ws, "tok", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := func() error {
		ctx := context.Background()
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.CreateRun(ctx, conn, "r9", string(orchestrator.RunReady), "h", "p")
		}); err != nil {
			return err
		}
		// go vet rejects unreachable code, so the error must flow through
		// a real call: executeLoop probes the CLI and fails fast.
		return srv.executeLoop(ctx, "r9")
	}(); err == nil {
		t.Fatal("expected a probe failure")
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		events, err := db.ListEvents(context.Background(), db, "r9", 10)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range events {
			if e.Type == "run.start_failed" {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("missing run.start_failed event")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
