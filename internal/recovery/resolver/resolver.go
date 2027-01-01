// Package resolver preserves explicitly inventoried, quiescent agent directories.
package resolver

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/evidence"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// Inventory is supplied by the trusted controller, never the agent. Roots must
// exhaustively cover interrupted outputs. Effects must identify independently
// reconciled Git refs, worktrees and runtime effects. An empty Roots list is
// permitted only when the controller proves no output directories exist.
// Default budgets cover a real repository workspace: a full baseline plus
// candidate output can exceed 8 MiB and 1000 entries. The limits stay bounded
// well below the resolver maximum and match the candidate/baseline workspace
// total byte limit.
const (
	DefaultMaxEntries = 10000
	DefaultMaxBytes   = int64(128 << 20)
)

type Inventory struct {
	Roots   []string `json:"roots"`
	Effects string   `json:"effects_sha256"`
}

// Discover must fail on unknown effects, incomplete inventory or uncertain
// ownership. It runs under the maintenance admission barrier and must be pure
// and repeatable. The digest must refer to independently durable evidence.
type Discover func(context.Context, recovery.Intent) (Inventory, error)

// Resolver implements recovery.Resolver under maintenance preconditions only.
// All roots, their ancestry, and the private archive directory must be stable;
// all writers (including manual writers) must already be excluded. It is not
// a race-proof filesystem sandbox and does not itself discover Git effects.
type Resolver struct {
	root       string
	store      evidence.Store
	discover   Discover
	maxEntries int
	maxBytes   int64
}

// New uses an existing private canonical directory for archives and manifests.
func New(root string, discover Discover, maxEntries int, maxBytes int64) (*Resolver, error) {
	store, err := evidence.Open(root)
	if err != nil {
		return nil, err
	}
	if discover == nil || maxEntries < 1 || maxEntries > 100000 || maxBytes < 1 || maxBytes > 1<<30 {
		return nil, errors.New("resolver: invalid configuration")
	}
	return &Resolver{root, store, discover, maxEntries, maxBytes}, nil
}

var _ recovery.Resolver = (*Resolver)(nil)

func digestOK(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == 32 && s == strings.ToLower(s)
}
func within(a, b string) bool {
	p, err := filepath.Rel(a, b)
	return err == nil && p != ".." && !strings.HasPrefix(p, ".."+string(filepath.Separator))
}
func overlap(a, b string) bool { return within(a, b) || within(b, a) }

func (r *Resolver) inventory(ctx context.Context, i recovery.Intent) (Inventory, error) {
	v, err := r.discover(ctx, i)
	if err != nil {
		return Inventory{}, err
	}
	if !digestOK(v.Effects) || len(v.Roots) > r.maxEntries || len(v.Roots) > 128 {
		return Inventory{}, errors.New("resolver: incomplete inventory")
	}
	v.Roots = append([]string{}, v.Roots...)
	slices.Sort(v.Roots)
	for j, p := range v.Roots {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p || !utf8.ValidString(p) || len(p) > 4096 || overlap(p, r.root) || overlap(p, i.Workspace) {
			return Inventory{}, errors.New("resolver: unsafe output root")
		}
		actual, e := filepath.EvalSymlinks(p)
		if e != nil || actual != p {
			return Inventory{}, errors.New("resolver: noncanonical output root")
		}
		for _, q := range v.Roots[:j] {
			if overlap(p, q) {
				return Inventory{}, errors.New("resolver: overlapping output roots")
			}
		}
	}
	return v, nil
}

// Resolve publishes a deterministic preservation archive before the manifest.
// Unknown effects or any failure leaves the intent unsettled in the caller.
func (r *Resolver) Resolve(ctx context.Context, i recovery.Intent, lease *workspace.Lease) (result string, retErr error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if lease == nil || lease.Root() != i.Workspace || overlap(r.root, i.Workspace) {
		return "", errors.New("resolver: workspace lease mismatch")
	}
	if _, err := evidence.Open(r.root); err != nil {
		return "", err
	}
	if i.Phase != "prepared" && i.Phase != "checkpointed" && i.Phase != "authorized" {
		return "", errors.New("resolver: invalid phase")
	}
	if i.Phase != "prepared" {
		id, ok := strings.CutPrefix(i.CheckpointRef, "refs/vibe/checkpoints/"+i.RunID+"/")
		if !ok {
			return "", errors.New("resolver: checkpoint identity")
		}
		if _, err := workspace.VerifyCheckpoint(ctx, lease, i.RunID, id, i.CheckpointCommit); err != nil {
			return "", err
		}
	} else if i.CheckpointRef != "" || i.CheckpointCommit != "" {
		return "", errors.New("resolver: unexpected checkpoint")
	}
	v, err := r.inventory(ctx, i)
	if err != nil {
		return "", err
	}
	var leases []*workspace.Lease
	defer func() {
		for _, l := range leases {
			retErr = errors.Join(retErr, l.Release())
		}
		if retErr != nil {
			result = ""
		}
	}()
	for _, root := range v.Roots {
		l, err := workspace.Acquire(root)
		if err != nil {
			return "", err
		}
		leases = append(leases, l)
		if l.Root() != root {
			return "", errors.New("resolver: root changed")
		}
	}
	f, err := os.CreateTemp(r.root, ".archive-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	h := sha256.New()
	err = r.archive(ctx, io.MultiWriter(f, h), v)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return "", err
	}
	id := hex.EncodeToString(h.Sum(nil))
	again, err := r.inventory(ctx, i)
	if err != nil {
		return "", err
	}
	if !slices.Equal(v.Roots, again.Roots) || v.Effects != again.Effects {
		return "", errors.New("resolver: inventory changed")
	}
	h.Reset()
	if err := r.archive(ctx, h, again); err != nil {
		return "", err
	}
	if hex.EncodeToString(h.Sum(nil)) != id {
		return "", errors.New("resolver: contents changed")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	path := filepath.Join(r.root, id+".tar")
	if err := os.Link(f.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	if err := r.verifyArchive(ctx, path, id); err != nil {
		return "", err
	}
	d, err := os.Open(r.root)
	if err != nil {
		return "", err
	}
	if err := errors.Join(d.Sync(), d.Close()); err != nil {
		return "", err
	}
	recovery.Transition(ctx, "before.evidence")
	manifest, err := r.store.Put(ctx, evidence.Manifest{Version: 1, Intent: i, PreservationSHA256: id})
	if err == nil {
		recovery.Transition(ctx, "after.evidence")
	}
	return manifest, err
}

// Verify checks the manifest binding and the preserved archive bytes. It does
// not independently establish the truth of the controller's inventory.
func (r *Resolver) Verify(ctx context.Context, i recovery.Intent, id string) error {
	m, err := r.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if m.Intent != i {
		return errors.New("resolver: intent mismatch")
	}
	return r.verifyArchive(ctx, filepath.Join(r.root, m.PreservationSHA256+".tar"), m.PreservationSHA256)
}

// VerifyAborted reopens preservation evidence after a crash between settlement
// and attempt bookkeeping. The manifest binds the pre-settlement revision.
func (r *Resolver) VerifyAborted(ctx context.Context, settled recovery.Intent, id string) error {
	if settled.Phase != "settled" || settled.Revision < 2 {
		return errors.New("resolver: invalid aborted settlement")
	}
	m, err := r.store.Get(ctx, id)
	if err != nil {
		return err
	}
	i := m.Intent
	if i.ID != settled.ID || i.RunID != settled.RunID || i.Workspace != settled.Workspace ||
		i.Revision+1 != settled.Revision || i.CheckpointRef != settled.CheckpointRef ||
		i.CheckpointCommit != settled.CheckpointCommit ||
		(i.Phase != "prepared" && i.Phase != "checkpointed" && i.Phase != "authorized") {
		return errors.New("resolver: aborted evidence mismatch")
	}
	return r.Verify(ctx, i, id)
}

func (r *Resolver) verifyArchive(ctx context.Context, path, id string) error {
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 {
		return errors.New("resolver: unsafe archive")
	}
	f, err := openFile(path)
	if err != nil {
		return err
	}
	h := sha256.New()
	// Tar overhead is bounded by path lengths, entry count and payload limits.
	maxSize := r.maxBytes + int64(r.maxEntries)*16384 + (1 << 21)
	n, e := io.Copy(h, io.LimitReader(&contextReader{ctx, f}, maxSize+1))
	if err := errors.Join(e, f.Close()); err != nil {
		return err
	}
	if n > maxSize || hex.EncodeToString(h.Sum(nil)) != id {
		return errors.New("resolver: archive digest mismatch")
	}
	return nil
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (c *contextReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

func (r *Resolver) archive(ctx context.Context, w io.Writer, v Inventory) (err error) {
	t := tar.NewWriter(w)
	defer func() { err = errors.Join(err, t.Close()) }()
	meta, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(meta) > 1<<20 {
		return errors.New("resolver: inventory too large")
	}
	if err := t.WriteHeader(&tar.Header{Name: "inventory.json", Mode: 0600, Size: int64(len(meta)), ModTime: time.Unix(0, 0)}); err != nil {
		return err
	}
	if _, err := t.Write(meta); err != nil {
		return err
	}
	count := 0
	var total int64
	for j, root := range v.Roots {
		base, err := os.Lstat(root)
		if err != nil {
			return err
		}
		if !base.IsDir() {
			return errors.New("resolver: output root not directory")
		}
		err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			count++
			if count > r.maxEntries {
				return errors.New("resolver: entry budget")
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			if !utf8.ValidString(rel) || len(rel) > 4096 || strings.EqualFold(entry.Name(), ".git") {
				return errors.New("resolver: unsupported path")
			}
			st, err := entry.Info()
			if err != nil {
				return err
			}
			if !sameDevice(base, st) || st.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
				return errors.New("resolver: unsafe filesystem entry")
			}
			name := fmt.Sprintf("roots/%d", j)
			if rel != "." {
				name += "/" + filepath.ToSlash(rel)
			}
			header := &tar.Header{Name: name, Mode: int64(st.Mode().Perm()), ModTime: time.Unix(0, 0)}
			if st.IsDir() {
				header.Typeflag = tar.TypeDir
				return t.WriteHeader(header)
			}
			if st.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(path)
				if err != nil {
					return err
				}
				if err := safeSymlinkTarget(root, rel, target); err != nil {
					return err
				}
				header.Typeflag = tar.TypeSymlink
				header.Linkname = target
				return t.WriteHeader(header)
			}
			if !regular(st) || st.Size() < 0 || st.Size() > r.maxBytes-total {
				return errors.New("resolver: unsupported file or byte budget")
			}
			total += st.Size()
			header.Size = st.Size()
			header.Typeflag = tar.TypeReg
			f, err := openFile(path)
			if err != nil {
				return err
			}
			defer func() { _ = f.Close() }()
			before, err := f.Stat()
			if err != nil {
				return err
			}
			if !sameStat(st, before) {
				return errors.New("resolver: file replaced")
			}
			if err := t.WriteHeader(header); err != nil {
				return err
			}
			n, err := io.CopyN(t, &contextReader{ctx, f}, st.Size())
			if err != nil || n != st.Size() {
				return errors.New("resolver: file read incomplete")
			}
			after, err := f.Stat()
			if err != nil {
				return err
			}
			current, err := os.Lstat(path)
			if err != nil {
				return err
			}
			if !sameStat(before, after) || !sameStat(after, current) {
				return errors.New("resolver: file changed")
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func safeSymlinkTarget(root, rel, target string) error {
	if target == "" || len(target) > 4096 || !utf8.ValidString(target) || strings.HasPrefix(target, "/") || strings.ContainsAny(target, "\\\x00\r\n") {
		return errors.New("resolver: unsafe symlink target")
	}
	parts := make([]string, 0)
	if dir := strings.TrimPrefix(filepath.ToSlash(filepath.Dir(rel)), "./"); dir != "." && dir != "" {
		parts = append(parts, strings.Split(dir, "/")...)
	}
	for _, part := range strings.Split(target, "/") {
		if part == "" {
			return errors.New("resolver: unsafe symlink target")
		}
		if part == "." {
			continue
		}
		if part == ".." {
			if len(parts) == 0 {
				return errors.New("resolver: escaping symlink target")
			}
			parts = parts[:len(parts)-1]
			continue
		}
		if !utf8.ValidString(part) || strings.ContainsAny(part, "\\\x00") || strings.EqualFold(part, ".git") {
			return errors.New("resolver: unsafe symlink target")
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return errors.New("resolver: unsafe symlink target")
	}
	resolved := filepath.Join(append([]string{root}, parts...)...)
	st, err := os.Lstat(resolved)
	if err != nil || st.Mode()&os.ModeSymlink != 0 || (!st.IsDir() && !st.Mode().IsRegular()) {
		return errors.New("resolver: unsafe symlink target")
	}
	real, err := filepath.EvalSymlinks(resolved)
	if err != nil {
		return errors.New("resolver: unsafe symlink target")
	}
	relReal, err := filepath.Rel(root, real)
	if err != nil || relReal == ".." || strings.HasPrefix(relReal, ".."+string(filepath.Separator)) {
		return errors.New("resolver: escaping symlink target")
	}
	for _, part := range strings.Split(filepath.ToSlash(relReal), "/") {
		if strings.EqualFold(part, ".git") {
			return errors.New("resolver: unsafe symlink target")
		}
	}
	return nil
}

func sameStat(a, b os.FileInfo) bool {
	return os.SameFile(a, b) && a.Mode() == b.Mode() && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime()) && regular(b)
}
