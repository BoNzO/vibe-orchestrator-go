package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// The continuity registry is an account-scoped record of execution journals
// and their unresolved state. It is NOT an execution authority: it never
// authorizes or performs work. It only denies a new execution admission while
// any journal in the same OS account remains unresolved, so deleting or
// recreating the per-run authority directory cannot be used as fencing.
//
// Scope: deleting both the journals and this registry is simultaneous
// destruction of every trusted resource, which is outside the threat model.
type continuityEntry struct {
	DB      string `json:"db"`
	Status  string `json:"status"`
	Updated string `json:"updated"`
}

type continuityRegistry struct {
	Version int               `json:"version"`
	Domains []continuityEntry `json:"domains"`
}

const continuityVersion = 1

// continuityPath is a sibling of the per-run authority directory, so a normal
// domain reset (removing the authority directory) does not remove it.
func continuityPath(domainRoot string) string {
	return filepath.Join(filepath.Dir(domainRoot), ".vibe-execution-continuity.json")
}

func (c *command) executionDomainRoot() (string, error) {
	if c.offlineDomainRoot != "" {
		return c.offlineDomainRoot, nil
	}
	account, err := user.Current()
	if err != nil || !filepath.IsAbs(account.HomeDir) {
		return "", errors.New("offline: cannot establish OS account authority")
	}
	return filepath.Join(account.HomeDir, ".vibe-execution-domain"), nil
}

func loadContinuity(path string) (continuityRegistry, error) {
	reg := continuityRegistry{Version: continuityVersion}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return reg, nil
	}
	if err != nil {
		return reg, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0077 != 0 || info.Size() > 64<<10 {
		return reg, errors.New("offline: unsafe continuity registry")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return reg, err
	}
	if err := json.Unmarshal(raw, &reg); err != nil {
		return reg, fmt.Errorf("offline: corrupt continuity registry: %w", err)
	}
	if reg.Version != continuityVersion {
		return reg, errors.New("offline: unsupported continuity registry")
	}
	seen := map[string]bool{}
	for _, e := range reg.Domains {
		if !filepath.IsAbs(e.DB) || filepath.Clean(e.DB) != e.DB || (e.Status != "active" && e.Status != "unresolved" && e.Status != "clean") || seen[e.DB] {
			return reg, errors.New("offline: invalid continuity registry entry")
		}
		seen[e.DB] = true
	}
	return reg, nil
}

func saveContinuity(path string, reg continuityRegistry) error {
	raw, err := json.Marshal(reg)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".continuity-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := errors.Join(tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

// blocksRunPlan reports whether a new execution admission is denied because any
// journal in this account is active or unresolved. A clean journal does not
// block; a genuinely new account starts with an empty registry.
func blocksRunPlan(reg continuityRegistry) (bool, string) {
	for _, e := range reg.Domains {
		if e.Status == "active" || e.Status == "unresolved" {
			return true, e.DB
		}
	}
	return false, ""
}

func updateContinuity(path, db, status string) error {
	reg, err := loadContinuity(path)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	found := false
	for i := range reg.Domains {
		if reg.Domains[i].DB == db {
			reg.Domains[i].Status, reg.Domains[i].Updated = status, now
			found = true
		}
	}
	if !found {
		reg.Domains = append(reg.Domains, continuityEntry{DB: db, Status: status, Updated: now})
	}
	return saveContinuity(path, reg)
}

// journalUnresolved reports whether the journal still holds any state that
// blocks a new execution admission: an open incident, an unsettled intent, an
// uncertain grant, an expected/uncertain request or an expected runtime effect.
func journalUnresolved(ctx context.Context, db *storage.DB) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM execution_incidents WHERE status='open')
		+ (SELECT COUNT(*) FROM execution_domain_incidents WHERE status='open')
		+ (SELECT COUNT(*) FROM execution_intents WHERE phase <> 'settled')
		+ (SELECT COUNT(*) FROM gateway_authorizations WHERE state='uncertain')
		+ (SELECT COUNT(*) FROM gateway_requests WHERE state IN ('expected','uncertain'))
		+ (SELECT COUNT(*) FROM execution_effects WHERE kind='runtime' AND state='expected')`).Scan(&n)
	if err != nil {
		return true, err
	}
	return n != 0, nil
}

// runOfflineContain records a journal as permanently unresolved in the account
// continuity registry. It never resolves, clears or mutates the journal and
// never claims fencing: it is the trusted containment procedure for ADR 0026.
func (c *command) runOfflineContain(dbPath, domainRoot string) int {
	if !filepath.IsAbs(dbPath) || filepath.Clean(dbPath) != dbPath {
		return c.fail("offline: contain requires an absolute clean journal path")
	}
	info, err := os.Lstat(dbPath)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return c.fail("offline: contain requires an existing regular journal")
	}
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		return c.fail("offline: contain open journal: %v", err)
	}
	defer func() { _ = db.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	unresolved, err := journalUnresolved(ctx, db)
	if err != nil {
		return c.fail("offline: contain inspect journal: %v", err)
	}
	if !unresolved {
		return c.fail("offline: journal has no unresolved effects; containment not applicable")
	}
	path := continuityPath(domainRoot)
	if err := updateContinuity(path, dbPath, "unresolved"); err != nil {
		return c.fail("offline: continuity registry: %v", err)
	}
	summary := map[string]any{"contained": true, "db": dbPath, "registry": path}
	_ = json.NewEncoder(c.out).Encode(summary)
	return ExitOK
}
