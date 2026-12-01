package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// One local OS account owns one offline execution domain. Neither a database
// flag nor a runtime alias may select another authority. This is a local
// ownership policy, not a claim that a connection name attests a remote host.
type offlineDomainConfig struct {
	DB, Control, Stages, Records, Proofs, Binary, Connection, Image string
	MockProviderURL                                                 string `json:"MockProviderURL,omitempty"`
	RelayBinary                                                     string `json:"RelayBinary,omitempty"`
	RelayHash                                                       string `json:"RelayHash,omitempty"`
}

// bindOfflineDomain serializes the entire product operation, including opening
// SQLite. A partial first write is retained and blocks later operations. The
// authority directory is selected by the OS account, never an environment or
// CLI override; tests inject a temporary directory through test-only code.
func bindOfflineDomain(root string, cfg offlineDomainConfig) (lease *workspace.Lease, err error) {
	if info, err := os.Lstat(root); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("offline: domain authority cannot be a symbolic alias")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	lease, err = workspace.Acquire(root)
	if err != nil {
		return nil, err
	}
	held := lease
	defer func() {
		if err != nil {
			err = errors.Join(err, held.Release())
			lease = nil
		}
	}()
	root = lease.Root()
	st, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if st.Mode().Perm()&0077 != 0 {
		return nil, errors.New("offline: domain authority must be private")
	}
	path := filepath.Join(root, "domain.json")
	raw, err := json.Marshal(struct {
		Version int
		Config  offlineDomainConfig
	}{1, cfg})
	if err != nil {
		return nil, err
	}
	info, statErr := os.Lstat(path)
	if statErr == nil {
		if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 16384 {
			return nil, errors.New("offline: unsafe domain authority")
		}
		existing, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil, readErr
		}
		if !bytes.Equal(existing, raw) {
			return nil, errors.New("offline: configuration differs from retained domain authority; automatic rebinding is forbidden")
		}
		journal, journalErr := os.Lstat(cfg.DB)
		if journalErr != nil || !journal.Mode().IsRegular() {
			return nil, errors.New("offline: retained domain journal missing or unsafe; automatic recreation is forbidden")
		}
		anchor, anchorErr := os.Lstat(filepath.Join(root, "journal.anchor"))
		if anchorErr != nil || !anchor.Mode().IsRegular() || !os.SameFile(journal, anchor) {
			return nil, errors.New("offline: journal identity changed or unavailable")
		}
		return lease, nil
	}
	if !errors.Is(statErr, os.ErrNotExist) {
		return nil, statErr
	}
	// Bootstrap is exclusive. Never adopt an existing journal, including an
	// empty one, or complete a partial binding automatically. The hard link
	// is an identity witness only; SQLite is never opened through that name.
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		return nil, errors.New("offline: incomplete authority; trusted reconciliation required")
	}
	journal, err := os.OpenFile(cfg.DB, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, fmt.Errorf("offline: bootstrap requires a new journal: %w", err)
	}
	if err = errors.Join(journal.Sync(), journal.Close()); err != nil {
		return nil, err
	}
	journalParent, err := os.Open(filepath.Dir(cfg.DB))
	if err != nil {
		return nil, err
	}
	if err = errors.Join(journalParent.Sync(), journalParent.Close()); err != nil {
		return nil, err
	}
	if err = os.Link(cfg.DB, filepath.Join(root, "journal.anchor")); err != nil {
		return nil, fmt.Errorf("offline: persist journal identity: %w", err)
	}
	marker, err := json.Marshal(initialJournalWatermark())
	if err != nil {
		return nil, err
	}
	w, err := os.OpenFile(filepath.Join(root, "journal.watermark"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	_, writeMarkerErr := fmt.Fprintln(w, string(marker))
	if err = errors.Join(writeMarkerErr, w.Sync(), w.Close()); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	_, writeErr := f.Write(raw)
	err = errors.Join(writeErr, f.Sync(), f.Close())
	if err != nil {
		return nil, fmt.Errorf("offline: persist domain authority: %w", err)
	}
	dir, err := os.Open(root)
	if err != nil {
		return nil, err
	}
	if err = errors.Join(dir.Sync(), dir.Close()); err != nil {
		return nil, err
	}
	// Persist the directory entry before any journal/runtime operation.
	parent, err := os.Open(filepath.Dir(root))
	if err != nil {
		return nil, err
	}
	if err = errors.Join(parent.Sync(), parent.Close()); err != nil {
		return nil, err
	}
	return lease, nil
}
