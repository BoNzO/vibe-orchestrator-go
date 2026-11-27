// Package evidence stores content-addressed recovery manifests in a trusted directory.
package evidence

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
)

const maxManifest = 64 << 10

// Manifest records an interrupted intent and the digest of independently preserved evidence.
// It is not itself proof of worker termination or of successful task completion.
type Manifest struct {
	Version            int             `json:"version"`
	Intent             recovery.Intent `json:"intent"`
	PreservationSHA256 string          `json:"preservation_sha256"`
}

// Store requires a private, stable directory exclusively controlled by the trusted host.
// The directory and its ancestors must not be writable by agents or other untrusted users.
type Store struct{ root string }

// Open validates the existing evidence directory. It never creates directories.
func Open(root string) (Store, error) {
	if !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return Store{}, errors.New("evidence: invalid root")
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return Store{}, err
	}
	if resolved != root {
		return Store{}, errors.New("evidence: noncanonical root")
	}
	info, err := os.Stat(root)
	if err != nil {
		return Store{}, err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return Store{}, errors.New("evidence: root not private")
	}
	return Store{root: root}, nil
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validDigest(s string) bool {
	b, err := hex.DecodeString(s)
	return err == nil && len(b) == sha256.Size && s == strings.ToLower(s)
}
func encode(m Manifest) ([]byte, error) {
	if m.Version != 1 || m.Intent.ID == "" || m.Intent.RunID == "" || m.Intent.Revision < 1 || !filepath.IsAbs(m.Intent.Workspace) || filepath.Clean(m.Intent.Workspace) != m.Intent.Workspace || !validDigest(m.PreservationSHA256) {
		return nil, errors.New("evidence: invalid manifest")
	}
	switch m.Intent.Phase {
	case "prepared":
		if m.Intent.CheckpointRef != "" || m.Intent.CheckpointCommit != "" {
			return nil, errors.New("evidence: unexpected checkpoint")
		}
	case "checkpointed", "authorized":
		if m.Intent.CheckpointRef == "" || m.Intent.CheckpointCommit == "" {
			return nil, errors.New("evidence: missing checkpoint")
		}
	default:
		return nil, errors.New("evidence: invalid phase")
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	if len(b) > maxManifest {
		return nil, errors.New("evidence: manifest too large")
	}
	return b, nil
}

// Put publishes a manifest without replacing existing evidence. It syncs the file and directory.
// A failure after publication leaves an immutable record which can be verified on retry.
func (s Store) Put(ctx context.Context, m Manifest) (id string, err error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if _, err := Open(s.root); err != nil {
		return "", err
	}
	b, err := encode(m)
	if err != nil {
		return "", err
	}
	id = digest(b)
	f, err := os.CreateTemp(s.root, ".pending-")
	if err != nil {
		return "", err
	}
	name := f.Name()
	defer func() {
		err = errors.Join(err, os.Remove(name))
		if err != nil {
			id = ""
		}
	}()
	_, writeErr := f.Write(b)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := os.Link(name, filepath.Join(s.root, id+".json")); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	got, err := s.Get(ctx, id)
	if err != nil {
		return "", err
	}
	if got != m {
		return "", errors.New("evidence: existing manifest mismatch")
	}
	d, err := os.Open(s.root)
	if err != nil {
		return "", err
	}
	if err := errors.Join(d.Sync(), d.Close()); err != nil {
		return "", err
	}
	return id, nil
}

// Get verifies the content digest, canonical encoding and manifest fields.
func (s Store) Get(ctx context.Context, id string) (Manifest, error) {
	var m Manifest
	if err := ctx.Err(); err != nil {
		return m, err
	}
	if !validDigest(id) {
		return m, errors.New("evidence: invalid ID")
	}
	if _, err := Open(s.root); err != nil {
		return m, err
	}
	path := filepath.Join(s.root, id+".json")
	info, err := os.Lstat(path)
	if err != nil {
		return m, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > maxManifest {
		return m, errors.New("evidence: unsafe file")
	}
	f, err := os.Open(path)
	if err != nil {
		return m, err
	}
	b, readErr := io.ReadAll(io.LimitReader(f, maxManifest+1))
	if err := errors.Join(readErr, f.Close()); err != nil {
		return m, err
	}
	if len(b) > maxManifest || digest(b) != id {
		return m, errors.New("evidence: digest mismatch")
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return Manifest{}, fmt.Errorf("evidence: decode: %w", err)
	}
	canonical, err := encode(m)
	if err != nil {
		return Manifest{}, err
	}
	if !bytes.Equal(b, canonical) {
		return Manifest{}, errors.New("evidence: noncanonical manifest")
	}
	return m, nil
}
