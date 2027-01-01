package phaseb

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestLayoutRejectsStaleExecutionRepo(t *testing.T) {
	cfg, _ := fixture(t)
	repo := filepath.Join(cfg.runDir(), "execution-repo")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "stale"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "execution-repo") {
		t.Fatalf("stale execution-repo accepted: %v", err)
	}
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	comp := &Composition{DB: db, Config: cfg}
	if err := comp.Seed(context.Background()); err == nil {
		t.Fatal("Seed admitted a stale execution-repo")
	}
	var attempts int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM attempts`).Scan(&attempts); err != nil || attempts != 0 {
		t.Fatalf("attempt consumed before admission: %d %v", attempts, err)
	}
}

func TestProductLayoutRequiresPrivateRoot(t *testing.T) {
	cfg, _ := fixture(t)
	if err := os.Chmod(cfg.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := validateProductLayout(cfg); err != nil {
		t.Fatalf("private product root refused: %v", err)
	}
	if err := os.Chmod(cfg.Root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := validateProductLayout(cfg); err == nil {
		t.Fatal("public product root accepted")
	}
}

func TestPauseWallAfterPlanNeedsRecordedBudget(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "ready", "h", "p"); err != nil {
		t.Fatal(err)
	}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return db.CreateBudget(ctx, conn, storage.Budget{RunID: "run", MaxAttempts: 1, MaxWallSeconds: 60, WallSemantics: storage.WallSemanticsActiveV2})
	}); err != nil {
		t.Fatal(err)
	}
	if err := pauseWallAfterPlan(ctx, db, "run"); err != nil {
		t.Fatal(err)
	}
}

func TestLayoutRejectsInvalidAndOverlappingPaths(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.Source = "relative"
	if err := validateLayoutPaths(cfg); err == nil {
		t.Fatal("relative source accepted")
	}
	cfg, _ = fixture(t)
	cfg.Records = cfg.Stages
	if err := validateLayoutPaths(cfg); err == nil {
		t.Fatal("overlapping roots accepted")
	}
	if withinPath("/a/b", "/a/bc") || !withinPath("/a/b", "/a/b/c") {
		t.Fatal("path containment mismatch")
	}
}

func TestPilotFilesystemPreflightRefusesMissingOutputs(t *testing.T) {
	cfg, _ := fixture(t)
	if err := os.Chmod(cfg.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := validateProductEnvironment(cfg); err != nil {
		t.Fatalf("complete fixture environment refused: %v", err)
	}
	if err := os.RemoveAll(filepath.Join(cfg.Stages, ".outputs")); err != nil {
		t.Fatal(err)
	}
	if err := validateProductEnvironment(cfg); err == nil || !strings.Contains(err.Error(), ".outputs") {
		t.Fatalf("missing output root accepted: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(cfg.Stages, ".outputs"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.Stages, ".outputs", "stale"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := validateProductEnvironment(cfg); err == nil || !strings.Contains(err.Error(), "not empty") {
		t.Fatalf("dirty output root accepted: %v", err)
	}
	if err := os.Remove(filepath.Join(cfg.Stages, ".outputs", "stale")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.Root, "stray"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
}
