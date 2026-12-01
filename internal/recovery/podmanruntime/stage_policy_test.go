package podmanruntime_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
)

func TestOpenCodeStageRejectsProjectConfiguration(t *testing.T) {
	for _, name := range []string{"opencode.json", "opencode.jsonc", ".opencode"} {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, name), []byte("hostile"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := podmanruntime.VerifyOpenCodeStage(root); err == nil {
			t.Fatalf("accepted %s", name)
		}
	}
	root := t.TempDir()
	if err := os.Symlink("elsewhere", filepath.Join(root, ".opencode")); err != nil {
		t.Fatal(err)
	}
	if err := podmanruntime.VerifyOpenCodeStage(root); err == nil {
		t.Fatal("accepted symlink alias")
	}
	clean := t.TempDir()
	if err := os.WriteFile(filepath.Join(clean, "README.md"), []byte("ok"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := podmanruntime.VerifyOpenCodeStage(clean); err != nil {
		t.Fatal(err)
	}
}

func TestOpenCodeStageRejectsNestedConfigurationWithoutRemovingIt(t *testing.T) {
	for _, name := range []string{"opencode.json", "opencode.jsonc", ".opencode"} {
		root := t.TempDir()
		nested := filepath.Join(root, "src", "component")
		if err := os.MkdirAll(nested, 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(nested, name)
		if err := os.WriteFile(path, []byte("hostile"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := podmanruntime.VerifyOpenCodeStage(root); err == nil {
			t.Fatalf("accepted nested %s", name)
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != "hostile" {
			t.Fatalf("rejected file was altered: %q %v", data, err)
		}
	}
}

func TestOpenCodeStageRejectsFileAndNestedSymlinks(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "outside.json")
	if err := os.WriteFile(target, []byte("hostile"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "opencode.json")); err != nil {
		t.Fatal(err)
	}
	if err := podmanruntime.VerifyOpenCodeStage(root); err == nil {
		t.Fatal("accepted symlinked opencode.json")
	}
	nested := filepath.Join(root, "src")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(nested, "opencode.jsonc")); err != nil {
		t.Fatal(err)
	}
	if err := podmanruntime.VerifyOpenCodeStage(root); err == nil {
		t.Fatal("accepted nested symlinked opencode.jsonc")
	}
}
