package cli_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/cli"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// FM-22 live/integration: deleting a run that exists only in this store
// removes the row and every artifact, and a second delete reports not
// found instead of inventing a success.
func TestDeleteSoleCopyRemovesAllArtifacts(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	dir := seedDeleteTarget(t, "sole-copy")
	if err := os.WriteFile(filepath.Join(dir, "delivery-manifest.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(filepath.Join(dir, "prd.md")); err == nil {
		sum := sha256.Sum256(raw)
		t.Logf("artifact prd.md.before %s", hex.EncodeToString(sum[:]))
	}
	openRun(t, func(db *storage.DB, ctx context.Context) {
		if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
			return db.AppendEvent(ctx, conn, "sole-copy", "", "run.created", "orchestrator", `{}`, "c")
		}); err != nil {
			t.Fatal(err)
		}
	})
	if code, _, errOut := runCLI(t, "delete", "--run", "sole-copy", "--yes"); code != cli.ExitOK {
		t.Fatalf("delete exit %d: %s", code, errOut)
	}
	if !runGone(t, "sole-copy") {
		t.Fatal("run row survived")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("artifact dir survived: %v", err)
	}
	if raw, err := os.ReadFile(filepath.Join(".vibe", "state.db")); err == nil {
		sum := sha256.Sum256(raw)
		t.Logf("artifact state.db.after %s", hex.EncodeToString(sum[:]))
	}
	code, _, errOut := runCLI(t, "delete", "--run", "sole-copy", "--yes")
	if code == cli.ExitOK || !strings.Contains(errOut, "not found") {
		t.Fatalf("second delete: exit %d, err %q", code, errOut)
	}
}

// FM-22: an unwritable store refuses the delete and leaves the run and its
// artifacts untouched; a failed delete is never reported as success.
func TestDeleteRefusesReadOnlyStore(t *testing.T) {
	fake := buildFakeCLI(t)
	initWs(t, fake)
	dir := seedDeleteTarget(t, "locked")
	stateDir := filepath.Join(".vibe")
	if err := os.Chmod(stateDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(stateDir, 0o700) })
	code, out, _ := runCLI(t, "delete", "--run", "locked", "--yes")
	if code == cli.ExitOK {
		t.Fatalf("read-only store accepted: %s", out)
	}
	_ = os.Chmod(stateDir, 0o700)
	if runGone(t, "locked") {
		t.Fatal("failed delete removed the run")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("failed delete removed artifacts: %v", err)
	}
}
