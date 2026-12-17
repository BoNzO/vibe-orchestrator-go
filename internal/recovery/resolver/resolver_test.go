package resolver_test

import (
	"archive/tar"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/evidence"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/resolver"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func fixture(t *testing.T) (string, string, recovery.Intent, *workspace.Lease) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "source")
	out := filepath.Join(root, "agent")
	store := filepath.Join(root, "store")
	for _, p := range []string{src, out, store} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	l, err := workspace.Acquire(src)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := l.Release(); err != nil {
			t.Error(err)
		}
	})
	return store, out, recovery.Intent{ID: "intent", RunID: "run", Workspace: src, Phase: "prepared", Revision: 1}, l
}
func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
}
func inv(out string) resolver.Inventory {
	return resolver.Inventory{Roots: []string{out}, Effects: strings.Repeat("a", 64)}
}
func makeResolver(t *testing.T, root string, d resolver.Discover, n int, b int64) *resolver.Resolver {
	t.Helper()
	r, err := resolver.New(root, d, n, b)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func TestPreserve(t *testing.T) {
	root, out, i, l := fixture(t)
	ctx := context.Background()
	write(t, filepath.Join(out, "a"), "data\x00")
	if err := os.Mkdir(filepath.Join(out, "empty"), 0700); err != nil {
		t.Fatal(err)
	}
	r := makeResolver(t, root, func(context.Context, recovery.Intent) (resolver.Inventory, error) { return inv(out), nil }, 20, 100)
	id, err := r.Resolve(ctx, i, l)
	if err != nil {
		t.Fatal(err)
	}
	again, err := r.Resolve(ctx, i, l)
	if err != nil || again != id {
		t.Fatalf("retry %s %v", again, err)
	}
	if err := r.Verify(ctx, i, id); err != nil {
		t.Fatal(err)
	}
	s, err := evidence.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	m, err := s.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, m.PreservationSHA256+".tar")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(f)
	found := false
	empty := false
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Name == "roots/0/a" {
			b, err := io.ReadAll(tr)
			if err != nil || string(b) != "data\x00" {
				t.Fatalf("archive %q %v", b, err)
			}
			found = true
		}
		if h.Name == "roots/0/empty" && h.Typeflag == tar.TypeDir {
			empty = true
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if !found || !empty {
		t.Fatal("missing entries")
	}
	b, err := os.ReadFile(filepath.Join(out, "a"))
	if err != nil || string(b) != "data\x00" {
		t.Fatal("source modified")
	}
	other := i
	other.Revision++
	if err := r.Verify(ctx, other, id); err == nil {
		t.Fatal("wrong intent accepted")
	}
	write(t, path, "tamper")
	if err := r.Verify(ctx, i, id); err == nil {
		t.Fatal("tampering accepted")
	}
	if _, err := r.Resolve(ctx, i, l); err == nil {
		t.Fatal("corruption replaced")
	}
}
func TestReject(t *testing.T) {
	for _, name := range []string{"symlink", "hardlink", "git", "entries", "bytes", "overlap", "source", "missing", "digest", "unknown", "changed-inventory", "changed-content", "busy", "cancel"} {
		t.Run(name, func(t *testing.T) {
			root, out, i, l := fixture(t)
			ctx := context.Background()
			p := filepath.Join(out, "a")
			write(t, p, "abc")
			v := inv(out)
			n := 20
			var b int64 = 100
			calls := 0
			switch name {
			case "symlink":
				if err := os.Symlink(p, filepath.Join(out, "link")); err != nil {
					t.Fatal(err)
				}
			case "hardlink":
				if err := os.Link(p, filepath.Join(out, "link")); err != nil {
					t.Fatal(err)
				}
			case "git":
				write(t, filepath.Join(out, ".git"), "bad")
			case "entries":
				n = 1
			case "bytes":
				b = 2
			case "overlap":
				v.Roots = append(v.Roots, out)
			case "source":
				v.Roots = []string{i.Workspace}
			case "missing":
				v.Roots = []string{filepath.Join(out, "missing")}
			case "digest":
				v.Effects = "bad"
			case "busy":
				lease, err := workspace.Acquire(out)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if err := lease.Release(); err != nil {
						t.Error(err)
					}
				})
			case "cancel":
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			r := makeResolver(t, root, func(context.Context, recovery.Intent) (resolver.Inventory, error) {
				calls++
				if name == "unknown" {
					return resolver.Inventory{}, errors.New("unknown effects")
				}
				if calls == 2 && name == "changed-inventory" {
					v.Effects = strings.Repeat("b", 64)
				}
				if calls == 2 && name == "changed-content" {
					write(t, p, "xyz")
				}
				return v, nil
			}, n, b)
			if id, err := r.Resolve(ctx, i, l); err == nil || id != "" {
				t.Fatalf("accepted %s %v", id, err)
			}
			files, err := os.ReadDir(root)
			if err != nil || len(files) != 0 {
				t.Fatalf("unexpected publication %v %v", files, err)
			}
		})
	}
}
func TestCheckpoint(t *testing.T) {
	root, out, i, l := fixture(t)
	ctx := context.Background()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", i.Workspace}, args...)...)
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v", b, err)
		}
		return strings.TrimSpace(string(b))
	}
	git("init")
	write(t, filepath.Join(i.Workspace, "file"), "base")
	git("add", "file")
	git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-m", "base")
	sha := git("rev-parse", "HEAD")
	cp, err := workspace.CreateCheckpoint(ctx, l, i.RunID, "cp", sha)
	if err != nil {
		t.Fatal(err)
	}
	i.Phase = "authorized"
	i.CheckpointRef = cp.Ref
	i.CheckpointCommit = sha
	r := makeResolver(t, root, func(context.Context, recovery.Intent) (resolver.Inventory, error) { return inv(out), nil }, 20, 100)
	if _, err := r.Resolve(ctx, i, l); err != nil {
		t.Fatal(err)
	}
	git("update-ref", "-d", i.CheckpointRef)
	if _, err := r.Resolve(ctx, i, l); err == nil {
		t.Fatal("missing checkpoint accepted")
	}
}
func TestConfigurationAndEmpty(t *testing.T) {
	root, _, i, l := fixture(t)
	ctx := context.Background()
	if _, err := resolver.New(root, nil, 1, 1); err == nil {
		t.Fatal("missing inventory accepted")
	}
	if _, err := resolver.New("relative", nil, 1, 1); err == nil {
		t.Fatal("invalid root accepted")
	}
	r := makeResolver(t, root, func(context.Context, recovery.Intent) (resolver.Inventory, error) {
		return resolver.Inventory{Effects: strings.Repeat("c", 64)}, nil
	}, 1, 1)
	if _, err := r.Resolve(ctx, i, nil); err == nil {
		t.Fatal("missing lease accepted")
	}
	if _, err := r.Resolve(ctx, i, l); err != nil {
		t.Fatal(err)
	}
}

func TestDefaultBudgetCoversMultiMegabyteWorkspace(t *testing.T) {
	root, out, i, l := fixture(t)
	ctx := context.Background()
	f, err := os.Create(filepath.Join(out, "big.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(9 << 20); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	r := makeResolver(t, root, func(context.Context, recovery.Intent) (resolver.Inventory, error) { return inv(out), nil }, resolver.DefaultMaxEntries, resolver.DefaultMaxBytes)
	id, err := r.Resolve(ctx, i, l)
	if err != nil {
		t.Fatalf("default budget rejected a realistic repository workspace: %v", err)
	}
	if err := r.Verify(ctx, i, id); err != nil {
		t.Fatalf("default budget archive did not verify: %v", err)
	}
}

func TestPreserveSafeSymlink(t *testing.T) {
	root, out, i, l := fixture(t)
	ctx := context.Background()
	write(t, filepath.Join(out, "real.txt"), "payload")
	if err := os.Mkdir(filepath.Join(out, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../real.txt", filepath.Join(out, "sub", "link")); err != nil {
		t.Fatal(err)
	}
	r := makeResolver(t, root, func(context.Context, recovery.Intent) (resolver.Inventory, error) { return inv(out), nil }, resolver.DefaultMaxEntries, resolver.DefaultMaxBytes)
	id, err := r.Resolve(ctx, i, l)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Verify(ctx, i, id); err != nil {
		t.Fatal(err)
	}
	s, err := evidence.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	m, err := s.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(root, m.PreservationSHA256+".tar"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	tr := tar.NewReader(f)
	found := false
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Name == "roots/0/sub/link" {
			if h.Typeflag != tar.TypeSymlink || h.Linkname != "../real.txt" {
				t.Fatalf("symlink archive entry = %c %q", h.Typeflag, h.Linkname)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("safe symlink missing from archive")
	}
}
