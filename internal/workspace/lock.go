// Package workspace provides cooperative execution ownership primitives.
// A lock is not a sandbox or proof that a previously launched worker is dead.
package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var (
	ErrBusy        = errors.New("workspace overlaps an active workspace")
	ErrUnsupported = errors.New("workspace locking unsupported on this platform")
)

// Lease owns an exclusive lock on the workspace directory and shared locks on
// its ancestors. The zero value is safe to release. Do not copy a Lease.
type Lease struct {
	root  string
	once  sync.Once
	files []*os.File
	err   error
}

// Root returns the canonical root resolved when ownership was acquired.
func (l *Lease) Root() string { return l.root }

// Release drops the cooperative ownership locks. Call only after all workers
// have stopped. A controller crash drops OS locks, but may leave workers alive:
// callers must reconcile durable execution intents before allowing new writes.
func (l *Lease) Release() error {
	l.once.Do(func() {
		for i := len(l.files) - 1; i >= 0; i-- {
			f := l.files[i]
			l.err = errors.Join(l.err, unlock(f), f.Close())
		}
		l.files = nil
	})
	return l.err
}

// Acquire fails fast when an identical or overlapping workspace is held.
// The directory must exist. No files are created in the workspace. This
// primitive assumes stable directory ancestry during a lease and a local
// filesystem supporting directory flock; it does not protect against rename,
// remount, manual edits, or a non-cooperating writer.
func Acquire(path string) (*Lease, error) {
	if path == "" {
		return nil, errors.New("workspace root is required")
	}
	if !supported() {
		return nil, ErrUnsupported
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	root, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace: %w", err)
	}
	// Open root and each ancestor top-down. Shared ancestors permit siblings;
	// exclusive root conflicts with shared ancestor locks of nested workspaces.
	var paths []string
	for p := root; ; p = filepath.Dir(p) {
		paths = append(paths, p)
		if filepath.Dir(p) == p {
			break
		}
	}
	l := &Lease{root: root}
	fail := func(err error) (*Lease, error) { return nil, errors.Join(err, l.Release()) }
	for i := len(paths) - 1; i >= 0; i-- {
		p := paths[i]
		f, err := openDirectory(p)
		if err != nil {
			return fail(fmt.Errorf("open workspace ancestor %q: %w", p, err))
		}
		info, err := f.Stat()
		if err != nil {
			_ = f.Close()
			return fail(fmt.Errorf("stat workspace directory %q: %w", p, err))
		}
		if !info.IsDir() {
			_ = f.Close()
			return fail(fmt.Errorf("workspace path %q is not a directory", p))
		}
		if err := tryLock(f, i == 0); err != nil {
			_ = f.Close()
			return fail(fmt.Errorf("lock workspace %q at %q: %w", root, p, err))
		}
		l.files = append(l.files, f)
	}
	// Detect path replacement during acquisition; long-lived mutations remain
	// outside the primitive's contract and must be prevented by the controller.
	for i, f := range l.files {
		a, err := f.Stat()
		if err != nil {
			return fail(err)
		}
		b, err := os.Stat(paths[len(paths)-1-i])
		if err != nil {
			return fail(err)
		}
		if !os.SameFile(a, b) {
			return fail(errors.New("workspace ancestry changed during acquisition"))
		}
	}
	return l, nil
}
