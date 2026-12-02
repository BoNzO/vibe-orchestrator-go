package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"syscall"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// The continuity registry is an account-scoped record of execution journals
// and their unresolved state. It is NOT an execution authority: it never
// authorizes or performs work. It only denies a new execution admission while
// any journal in the same OS account remains unresolved, so deleting or
// recreating the per-run authority directory cannot be used as fencing.
//
// Lock order: a caller that already holds the domain lease may acquire the
// continuity lock. No code acquires a domain lease while holding it. The
// containment command takes only the continuity lock. The lock file is a
// stable sibling of the registry and of the resettable authority directory, so
// replacing the registry by rename or removing the authority does not affect
// mutual exclusion.
//
// Scope: deleting both the journals and this registry/lock is simultaneous
// destruction of every trusted resource, which is outside the threat model.
type continuityEntry struct {
	DB      string `json:"db"`
	Dev     uint64 `json:"dev,omitempty"`
	Ino     uint64 `json:"ino,omitempty"`
	Status  string `json:"status"`
	Token   string `json:"token,omitempty"`
	Updated string `json:"updated"`
}

type continuityRegistry struct {
	Version int               `json:"version"`
	Domains []continuityEntry `json:"domains"`
}

const continuityVersion = 1

// continuityBeforeRename is a test seam invoked after the temp registry is
// written and before the atomic rename. Production leaves it nil.
var continuityBeforeRename = func() {}

func continuityPath(domainRoot string) string {
	return filepath.Join(filepath.Dir(domainRoot), ".vibe-execution-continuity.json")
}

func continuityLockPath(domainRoot string) string {
	return filepath.Join(filepath.Dir(domainRoot), ".vibe-execution-continuity.lock")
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

type continuityLock struct{ f *os.File }

func acquireContinuityLock(domainRoot string) (*continuityLock, error) {
	path := continuityLockPath(domainRoot)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, err
	}
	return &continuityLock{f: f}, nil
}

func (l *continuityLock) release() error {
	ferr := syscall.Flock(int(l.f.Fd()), syscall.LOCK_UN)
	cerr := l.f.Close()
	return errors.Join(ferr, cerr)
}

func identityOf(path string) (uint64, uint64, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, 0, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return 0, 0, errors.New("offline: journal is not a regular file")
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, errors.New("offline: journal identity unavailable")
	}
	return uint64(st.Dev), st.Ino, nil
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
		if !filepath.IsAbs(e.DB) || filepath.Clean(e.DB) != e.DB || (e.Status != "active" && e.Status != "unresolved" && e.Status != "clean") || len(e.Token) > 64 {
			return reg, errors.New("offline: invalid continuity registry entry")
		}
		key := fmt.Sprintf("%s|%d|%d", e.DB, e.Dev, e.Ino)
		if seen[key] {
			return reg, errors.New("offline: duplicate continuity registry entry")
		}
		seen[key] = true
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
	continuityBeforeRename()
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
// journal in this account is active or unresolved. Entries without identity
// (legacy) also block; a new file at the same path cannot clear them.
func blocksRunPlan(reg continuityRegistry) (bool, string) {
	for _, e := range reg.Domains {
		if e.Status == "active" || e.Status == "unresolved" {
			return true, e.DB
		}
	}
	return false, ""
}

func findEntry(reg *continuityRegistry, db string, dev, ino uint64) int {
	for i := range reg.Domains {
		if reg.Domains[i].DB == db && reg.Domains[i].Dev == dev && reg.Domains[i].Ino == ino {
			return i
		}
	}
	return -1
}

func upsertEntry(reg *continuityRegistry, db string, dev, ino uint64, status, token string) {
	now := time.Now().UTC().Format(time.RFC3339)
	if i := findEntry(reg, db, dev, ino); i >= 0 {
		reg.Domains[i].Status, reg.Domains[i].Token, reg.Domains[i].Updated = status, token, now
		return
	}
	reg.Domains = append(reg.Domains, continuityEntry{DB: db, Dev: dev, Ino: ino, Status: status, Token: token, Updated: now})
}

func randomToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// precheckRunPlan is the fast pre-bind admission check. The authoritative
// check-and-mark-active sequence runs again after the domain lease is held.
func precheckRunPlan(domainRoot string) error {
	lock, err := acquireContinuityLock(domainRoot)
	if err != nil {
		return err
	}
	defer func() { _ = lock.release() }()
	reg, err := loadContinuity(continuityPath(domainRoot))
	if err != nil {
		return err
	}
	if blocked, journal := blocksRunPlan(reg); blocked {
		return fmt.Errorf("offline: execution domain is quarantined: unreconciled journal %s; a reset or new authority is not fencing", journal)
	}
	return nil
}

// markActiveLocked writes an active entry for this journal identity and returns
// a token the finalizer must present. Caller holds the lock.
func markActiveLocked(domainRoot string, dbPath string) (continuityRegistry, string, error) {
	reg, err := loadContinuity(continuityPath(domainRoot))
	if err != nil {
		return reg, "", err
	}
	dev, ino, err := identityOf(dbPath)
	if err != nil {
		return reg, "", err
	}
	token, err := randomToken()
	if err != nil {
		return reg, "", err
	}
	upsertEntry(&reg, dbPath, dev, ino, "active", token)
	if err := saveContinuity(continuityPath(domainRoot), reg); err != nil {
		return reg, "", err
	}
	return reg, token, nil
}

// admitRunPlan atomically re-checks the account quarantine and marks this
// journal active. It is called while the domain lease is held.
func admitRunPlan(domainRoot, dbPath string) (string, error) {
	lock, err := acquireContinuityLock(domainRoot)
	if err != nil {
		return "", err
	}
	defer func() { _ = lock.release() }()
	reg, err := loadContinuity(continuityPath(domainRoot))
	if err != nil {
		return "", err
	}
	if blocked, journal := blocksRunPlan(reg); blocked {
		return "", fmt.Errorf("offline: execution domain is quarantined: unreconciled journal %s; a reset or new authority is not fencing", journal)
	}
	_, token, err := markActiveLocked(domainRoot, dbPath)
	return token, err
}

// markActive records a reconciliation attempt (resume/recover-result) without
// an admission gate. Caller holds the domain lease; this acquires only the
// continuity lock.
func markActive(domainRoot, dbPath string) (string, error) {
	lock, err := acquireContinuityLock(domainRoot)
	if err != nil {
		return "", err
	}
	defer func() { _ = lock.release() }()
	_, token, err := markActiveLocked(domainRoot, dbPath)
	return token, err
}

// finalizeContinuity recomputes the journal state under the lock and updates
// only its own token. A contain that superseded the token wins; no other
// journal's block can be cleared.
func finalizeContinuity(domainRoot, dbPath string, dbHandle *storage.DB, token string) error {
	lock, err := acquireContinuityLock(domainRoot)
	if err != nil {
		return err
	}
	defer func() { _ = lock.release() }()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	unresolved, uerr := journalUnresolved(ctx, dbHandle)
	dev, ino, ierr := identityOf(dbPath)
	if ierr != nil {
		return ierr
	}
	reg, err := loadContinuity(continuityPath(domainRoot))
	if err != nil {
		return err
	}
	i := findEntry(&reg, dbPath, dev, ino)
	if i < 0 || reg.Domains[i].Token != token {
		return nil // another run or containment owns this entry
	}
	status := "clean"
	if uerr != nil || unresolved {
		status = "unresolved"
	}
	reg.Domains[i].Status, reg.Domains[i].Token, reg.Domains[i].Updated = status, "", time.Now().UTC().Format(time.RFC3339)
	return saveContinuity(continuityPath(domainRoot), reg)
}

// containJournal verifies the journal with a read-only handle and records
// permanent containment. A pending WAL or any read/query failure is treated as
// unverifiable: containment is recorded conservatively (unresolved) instead of
// assuming clean. A coherently read and genuinely clean journal is refused. It
// never resolves, clears or mutates the journal.
func containJournal(domainRoot, dbPath string) (conservative bool, err error) {
	lock, err := acquireContinuityLock(domainRoot)
	if err != nil {
		return false, err
	}
	defer func() { _ = lock.release() }()
	ro, err := storage.OpenReadOnly(dbPath)
	if err != nil {
		// Pending WAL, unreadable database or any other verification failure:
		// never report clean, record the conservative block.
		return true, recordContainment(domainRoot, dbPath)
	}
	defer func() { _ = ro.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	unresolved, uerr := journalUnresolved(ctx, ro)
	if uerr != nil {
		return true, recordContainment(domainRoot, dbPath)
	}
	if werr := ro.ReadOnlyUnchanged(); werr != nil {
		return true, recordContainment(domainRoot, dbPath)
	}
	if !unresolved {
		return false, errors.New("offline: journal has no unresolved effects; containment not applicable")
	}
	return false, recordContainment(domainRoot, dbPath)
}

// recordContainment upserts a permanent unresolved entry for this journal
// identity. It never clears another entry and never touches the journal.
func recordContainment(domainRoot, dbPath string) error {
	dev, ino, err := identityOf(dbPath)
	if err != nil {
		return err
	}
	reg, err := loadContinuity(continuityPath(domainRoot))
	if err != nil {
		return err
	}
	upsertEntry(&reg, dbPath, dev, ino, "unresolved", "")
	return saveContinuity(continuityPath(domainRoot), reg)
}

// journalUnresolved reports whether the journal still holds any state that
// blocks a new execution admission.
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

// runOfflineContain is the trusted containment procedure for ADR 0026.
func (c *command) runOfflineContain(dbPath, domainRoot string) int {
	if !filepath.IsAbs(dbPath) || filepath.Clean(dbPath) != dbPath {
		return c.fail("offline: contain requires an absolute clean journal path")
	}
	info, err := os.Lstat(dbPath)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return c.fail("offline: contain requires an existing regular journal")
	}
	conservative, err := containJournal(domainRoot, dbPath)
	if err != nil {
		return c.fail("offline: contain: %v", err)
	}
	_ = json.NewEncoder(c.out).Encode(map[string]any{"contained": true, "conservative": conservative, "db": dbPath, "registry": continuityPath(domainRoot)})
	return ExitOK
}
