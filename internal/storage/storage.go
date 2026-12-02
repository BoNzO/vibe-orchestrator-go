// Package storage owns SQLite persistence: schema migrations,
// transactions, the append-only event store and fenced leases.
// The orchestrator decides transitions; this package persists them.
package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	_ "modernc.org/sqlite"
)

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("storage: not found")

// ErrLeaseHeld means another live attempt owns the task lease.
var ErrLeaseHeld = errors.New("storage: lease held by a live attempt")

// ErrLeaseMismatch means the fencing token does not match the lease.
var ErrLeaseMismatch = errors.New("storage: fencing token mismatch")

// Conn abstracts *sql.DB and *sql.Tx so repositories run inside or
// outside transactions without code duplication.
type Conn interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// DB is the SQLite handle. A single writer connection serializes writes.
type DB struct {
	sql   *sql.DB
	path  string
	clock clock.Clock

	readOnly bool
	mainInfo os.FileInfo
	walInfo  os.FileInfo
}

// Open connects to path with WAL, foreign keys, a busy timeout and full
// synchronous mode. Use a temp-dir file in tests, never :memory:, so the
// tested configuration matches production. The database file and its
// parent directory are restricted to the owner: runs, plans, approvals
// and evidence are not world-readable.
func Open(path string, c clock.Clock) (*DB, error) {
	if path == "" {
		return nil, fmt.Errorf("storage: empty path")
	}
	if c == nil {
		c = clock.System{}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("storage: resolve path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return nil, fmt.Errorf("storage: create parent dir: %w", err)
	}
	dsn := "file:" + escapeDSNPath(abs) +
		"?_pragma=foreign_keys(1)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)" +
		"&_pragma=synchronous(FULL)"
	handle, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("storage: open: %w", err)
	}
	handle.SetMaxOpenConns(1)
	if err := handle.Ping(); err != nil {
		_ = handle.Close()
		return nil, fmt.Errorf("storage: ping: %w", err)
	}
	// SQLite inherits the umask; state must stay owner-only.
	for _, f := range []string{abs, abs + "-wal", abs + "-shm"} {
		if _, err := os.Stat(f); err == nil {
			if err := os.Chmod(f, 0o600); err != nil {
				_ = handle.Close()
				return nil, fmt.Errorf("storage: secure %s: %w", f, err)
			}
		}
	}
	info, err := os.Stat(abs)
	if err != nil {
		_ = handle.Close()
		return nil, fmt.Errorf("storage: stat main journal: %w", err)
	}
	return &DB{sql: handle, path: abs, clock: c, mainInfo: info}, nil
}

// ErrJournalWALPending reports a journal with a non-empty WAL. immutable=1
// ignores such a WAL, so a read could miss committed incidents, intents or
// expected requests. The caller must treat the state as unverifiable and
// contain conservatively; no checkpoint or sidecar write is performed here.
var ErrJournalWALPending = errors.New("storage: journal has a pending WAL; coherent read unavailable")

// OpenReadOnly opens an existing journal without writing anything: no WAL
// switch, no directory creation, no chmod and query_only. immutable=1 tells
// SQLite to skip locking and sidecar creation, so containment cannot alter the
// journal or its -wal/-shm files. A non-empty WAL is refused rather than
// silently ignored: the caller must fail closed instead of assuming clean.
func OpenReadOnly(path string) (*DB, error) {
	if path == "" {
		return nil, fmt.Errorf("storage: empty path")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("storage: resolve path: %w", err)
	}
	info, err := os.Lstat(abs)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("storage: read-only open requires a regular journal")
	}
	if wal, werr := os.Stat(abs + "-wal"); werr == nil && wal.Size() > 0 {
		return nil, ErrJournalWALPending
	} else if werr != nil && !errors.Is(werr, os.ErrNotExist) {
		return nil, fmt.Errorf("storage: inspect journal WAL: %w", werr)
	}
	dsn := "file:" + escapeDSNPath(abs) +
		"?mode=ro&immutable=1" +
		"&_pragma=query_only(1)" +
		"&_pragma=busy_timeout(5000)"
	handle, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("storage: open read-only: %w", err)
	}
	handle.SetMaxOpenConns(1)
	if err := handle.Ping(); err != nil {
		_ = handle.Close()
		return nil, fmt.Errorf("storage: ping read-only: %w", err)
	}
	mainInfo, err := os.Stat(abs)
	if err != nil {
		_ = handle.Close()
		return nil, fmt.Errorf("storage: inspect read-only journal: %w", err)
	}
	walInfo, walErr := os.Stat(abs + "-wal")
	if walErr != nil && !errors.Is(walErr, os.ErrNotExist) {
		_ = handle.Close()
		return nil, fmt.Errorf("storage: inspect journal WAL: %w", walErr)
	}
	if walErr == nil && walInfo.Size() > 0 {
		_ = handle.Close()
		return nil, ErrJournalWALPending
	}
	return &DB{sql: handle, path: abs, clock: clock.System{}, readOnly: true, mainInfo: mainInfo, walInfo: walInfo}, nil
}

// ReadOnlyUnchanged rechecks the journal and WAL after a read-only query. It
// detects a WAL that appeared or grew after OpenReadOnly, and any replacement
// of the main journal. immutable=1 ignores such a WAL, so a changed snapshot is
// unverifiable and the caller must contain conservatively.
func (db *DB) ReadOnlyUnchanged() error {
	if db == nil || !db.readOnly || db.mainInfo == nil {
		return fmt.Errorf("storage: not a read-only snapshot")
	}
	mainInfo, err := os.Stat(db.path)
	if err != nil || !os.SameFile(db.mainInfo, mainInfo) || db.mainInfo.Size() != mainInfo.Size() || !db.mainInfo.ModTime().Equal(mainInfo.ModTime()) {
		return ErrJournalWALPending
	}
	walInfo, walErr := os.Stat(db.path + "-wal")
	if walErr != nil {
		if errors.Is(walErr, os.ErrNotExist) {
			if db.walInfo != nil {
				return ErrJournalWALPending
			}
			return nil
		}
		return fmt.Errorf("storage: inspect journal WAL: %w", walErr)
	}
	if walInfo.Size() > 0 || db.walInfo == nil || !os.SameFile(db.walInfo, walInfo) {
		return ErrJournalWALPending
	}
	return nil
}

// Close releases the handle.
func (db *DB) Close() error {
	return db.sql.Close()
}

// Path returns the absolute filesystem path of the state database.
// Engines pass it to worktree snapshots so volatile SQLite sidecars
// (WAL/SHM, rewritten by every connection including readers) never
// invalidate attempt diffs.
func (db *DB) Path() string {
	return db.path
}

// MainFileInfo returns the file identity captured when the handle was opened.
// Read-only and authority adapters use it to detect replacement at the same
// path; a fresh os.Stat(path) alone cannot prove the open handle's identity.
func (db *DB) MainFileInfo() (os.FileInfo, error) {
	if db.mainInfo == nil {
		return nil, errors.New("storage: main journal identity unavailable")
	}
	return db.mainInfo, nil
}

// ExecContext runs a statement outside a transaction.
func (db *DB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return db.sql.ExecContext(ctx, query, args...)
}

// QueryContext runs a query outside a transaction.
func (db *DB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return db.sql.QueryContext(ctx, query, args...)
}

// QueryRowContext runs a single-row query outside a transaction.
func (db *DB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return db.sql.QueryRowContext(ctx, query, args...)
}

// Transact runs fn inside a transaction, committing on nil and rolling
// back otherwise. State transitions and their audit events must share
// one Transact call so neither can persist without the other.
func (db *DB) Transact(ctx context.Context, fn func(context.Context, Conn) error) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("storage: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("storage: commit: %w", err)
	}
	return nil
}

// escapeDSNPath escapes the characters that would otherwise terminate the
// SQLite URI path: '?' starts the query string, '#' the fragment, and '%'
// is the escape itself. Spaces are legal unescaped in SQLite URIs.
func escapeDSNPath(path string) string {
	return strings.NewReplacer("%", "%25", "?", "%3F", "#", "%23").Replace(path)
}

// Now returns the current UTC time for callers that need a clock outside
// transactions, such as approval expiry computation.
func (db *DB) Now() time.Time {
	return db.clock.Now().UTC()
}

// timestampFormat is fixed-width RFC3339 with nanoseconds always present,
// so lexical ordering of stored timestamps matches chronological order.
// time.RFC3339Nano omits trailing zeros and would misorder "…:00Z" after
// "…:00.5Z".
const timestampFormat = "2006-01-02T15:04:05.000000000Z07:00"

func (db *DB) now() string {
	return db.clock.Now().UTC().Format(timestampFormat)
}

func nullIfEmpty(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
