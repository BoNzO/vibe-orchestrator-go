package phaseb

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestProductCheckValidatesWithoutCreatingRun(t *testing.T) {
	cfg, _ := fixture(t)
	if err := os.Chmod(cfg.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.MaxAttempts, cfg.MaxReplans = 1, 1
	cfg.MaxWallSeconds, cfg.MaxInputTokens, cfg.MaxOutputTokens = 60, 10, 10
	cfg.MaxCostUSD, cfg.RecoveryReserveUSD = 1, 0
	cfg.WallSemantics = storage.WallSemanticsActiveV2
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(cfg.Root, "product.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := ProductMainWithIO([]string{"--config", path, "--check"}, nil, &out, &errOut); code != 0 {
		t.Fatalf("product check failed: code=%d err=%s", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(cfg.runDir(), "state.db")); !os.IsNotExist(err) {
		t.Fatalf("check mutated state: %v", err)
	}
}

func TestProductMainRefusesNonProductArgs(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--guest", "--config", "x"},
		{"--reconcile-network", "--config", "x"},
		{"--plan", "--run", "--config", "x"},
		{"--plan", "--config", "x", "extra"},
		{"--plan"},
	} {
		if code := ProductMainWithIO(args, nil, &out, &errOut); code == 0 {
			t.Fatalf("product entry accepted %v", args)
		}
	}
}
