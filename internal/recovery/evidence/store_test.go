package evidence_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/evidence"
)

func fixture(t *testing.T) (evidence.Store, string, evidence.Manifest) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	s, err := evidence.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return s, root, evidence.Manifest{Version: 1, Intent: recovery.Intent{ID: "intent", RunID: "run", Workspace: root, Phase: "prepared", Revision: 1}, PreservationSHA256: strings.Repeat("a", 64)}
}
func TestRoundTrip(t *testing.T) {
	s, root, m := fixture(t)
	ctx := context.Background()
	id, err := s.Put(ctx, m)
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := evidence.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reopened.Get(ctx, id)
	if err != nil || got != m {
		t.Fatalf("got %v %v", got, err)
	}
	again, err := s.Put(ctx, m)
	if err != nil || again != id {
		t.Fatalf("retry %s %v", again, err)
	}
	if err := os.WriteFile(filepath.Join(root, id+".json"), []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, id); err == nil {
		t.Fatal("tampering accepted")
	}
	if _, err := s.Put(ctx, m); err == nil {
		t.Fatal("replacement accepted")
	}
}
func TestConcurrent(t *testing.T) {
	s, _, m := fixture(t)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Put(context.Background(), m); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}
func TestReject(t *testing.T) {
	s, root, m := fixture(t)
	ctx := context.Background()
	for _, id := range []string{"../x", strings.Repeat("a", 64)} {
		if _, err := s.Get(ctx, id); err == nil {
			t.Fatal("bad ID accepted")
		}
	}
	for _, phase := range []string{"settled", "authorized", "checkpointed"} {
		bad := m
		bad.Intent.Phase = phase
		if _, err := s.Put(ctx, bad); err == nil {
			t.Fatal("bad phase accepted")
		}
	}
	bad := m
	bad.Intent.CheckpointRef = "unexpected"
	if _, err := s.Put(ctx, bad); err == nil {
		t.Fatal("unexpected checkpoint accepted")
	}
	bad = m
	bad.PreservationSHA256 = "bad"
	if _, err := s.Put(ctx, bad); err == nil {
		t.Fatal("bad digest accepted")
	}
	c, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.Put(c, m); err == nil {
		t.Fatal("cancel ignored")
	}
	if _, err := s.Get(c, strings.Repeat("a", 64)); err == nil {
		t.Fatal("cancel ignored")
	}
	if _, err := evidence.Open("relative"); err == nil {
		t.Fatal("relative root accepted")
	}
	if err := os.Chmod(root, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := evidence.Open(root); err == nil {
		t.Fatal("public root accepted")
	}
}
