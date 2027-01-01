package phaseb

import (
	"os"
	"testing"
)

func TestProjectRecipePropagationConfigAndGuest(t *testing.T) {
	t.Setenv("VIBE_PROJECT", "")
	cfg := Config{RunID: "r", Project: "P2"}
	if cfg.projectName() != "P2" {
		t.Fatalf("explicit project = %q", cfg.projectName())
	}
	if guestLoopConfig(cfg).Project != "P2" {
		t.Fatalf("guest loop project = %q", guestLoopConfig(cfg).Project)
	}
	t.Setenv("VIBE_PROJECT", "P4")
	envCfg := Config{RunID: "r"}
	if envCfg.projectName() != "P4" || guestLoopConfig(envCfg).Project != "P4" {
		t.Fatalf("env project not propagated: %q / %q", envCfg.projectName(), guestLoopConfig(envCfg).Project)
	}
	// Explicit config wins over environment.
	cfg.Project = "P5"
	if cfg.projectName() != "P5" {
		t.Fatalf("explicit project did not override env: %q", cfg.projectName())
	}
	if os.Getenv("VIBE_PROJECT") != "P4" {
		t.Fatal("test env changed unexpectedly")
	}
}
