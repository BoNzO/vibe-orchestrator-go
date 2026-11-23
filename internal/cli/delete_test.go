package cli_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func seedDeleteTarget(t *testing.T, runID string) string {
	t.Helper()
	openRun(t, func(db *storage.DB, ctx context.Context) {
		err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.CreateRun(ctx, conn, runID, "blocked", "h", ".vibe/runs/"+runID+"/prd.md")
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	dir := filepath.Join(".vibe", "runs", runID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "prd.md"), []byte("# "+runID), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runGone(t *testing.T, runID string) bool {
	t.Helper()
	gone := false
	openRun(t, func(db *storage.DB, ctx context.Context) {
		err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			_, err := db.GetRun(ctx, conn, runID)
			if err == storage.ErrNotFound {
				gone = true
				return nil
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	return gone
}

func TestDeleteRequiresYes(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	dir := seedDeleteTarget(t, "r-no")
	keep := filepath.Join("code.go")
	if err := os.WriteFile(keep, []byte("package main"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runCLI(t, "delete", "--run", "r-no"); code == cli.ExitOK {
		t.Fatal("delete without --yes must refuse")
	}
	if runGone(t, "r-no") {
		t.Fatal("refused run must survive")
	}
	if _, err := os.Stat(filepath.Join(dir, "prd.md")); err != nil {
		t.Fatalf("artifacts must survive refusal: %v", err)
	}
}

func TestDeleteYesRemoves(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	dir := seedDeleteTarget(t, "r-yes")
	code, out, errOut := runCLI(t, "delete", "--run", "r-yes", "--yes")
	if code != cli.ExitOK {
		t.Fatalf("delete: exit %d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "deleted run r-yes") {
		t.Fatalf("confirmation must name the run:\n%s", out)
	}
	if !runGone(t, "r-yes") {
		t.Fatal("run must be gone")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("artifact dir must be gone: %v", err)
	}
}

func TestDeleteUnknown(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	code, _, errOut := runCLI(t, "delete", "--run", "nope", "--yes")
	if code == cli.ExitOK {
		t.Fatal("unknown run must fail")
	}
	if !strings.Contains(errOut, "not found") {
		t.Fatalf("must say not found:\n%s", errOut)
	}
}

func TestDeleteJSON(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	seedDeleteTarget(t, "r-json")
	code, out, errOut := runCLI(t, "delete", "--run", "r-json", "--yes", "--json")
	if code != cli.ExitOK {
		t.Fatalf("delete --json: exit %d\n%s", code, errOut)
	}
	var res struct {
		RunID            string `json:"run_id"`
		OK               bool   `json:"ok"`
		ArtifactsRemoved bool   `json:"artifacts_removed"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if !res.OK || res.RunID != "r-json" || !res.ArtifactsRemoved {
		t.Fatalf("unexpected result: %+v", res)
	}
}
