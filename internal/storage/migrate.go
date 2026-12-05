package storage

import (
	"context"
	"embed"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// splitMarker separates statements; triggers contain semicolons, so a
// naive split on ";" would corrupt them.
const splitMarker = "-- migrate: split"

// currentVersion is the latest embedded migration version.
const currentVersion = 17

// Migrate brings the database to currentVersion, applying every missing
// migration in order, each in its own transaction. When an existing
// database is behind, a consistent pre-upgrade copy is written first.
// Busy errors are retried briefly: a second local process (e.g. CLI next
// to a running serve) may hold the write lock.
func (db *DB) Migrate(ctx context.Context) error {
	var last error
	deadline := db.clock.Now().Add(30 * time.Second)
	// The deadline uses the injectable clock for hermetic tests. A frozen
	// clock plus a persistent busy error would spin forever, so the loop
	// is also bounded by iteration count: either bound stops the retry.
	for i := 0; ; i++ {
		last = db.migrateOnce(ctx)
		if last == nil {
			return nil
		}
		if !isBusyError(last) || !db.clock.Now().Before(deadline) || i >= 300 {
			return last
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}
func isBusyError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "database is locked") ||
		strings.Contains(msg, "database table is locked") ||
		strings.Contains(msg, "database is busy") ||
		strings.Contains(msg, "busy")
}

func (db *DB) migrateOnce(ctx context.Context) error {
	if err := db.ensureVersionTable(ctx); err != nil {
		return err
	}
	have, err := db.migratedVersion(ctx)
	if err != nil {
		return err
	}
	if have > currentVersion {
		return fmt.Errorf("storage: database version %d is newer than binary %d", have, currentVersion)
	}
	if have == currentVersion {
		return nil
	}
	if err := db.maybeBackup(); err != nil {
		return err
	}
	for v := have + 1; v <= currentVersion; v++ {
		statements, err := loadMigration(v)
		if err != nil {
			return err
		}
		version := v
		err = db.Transact(ctx, func(ctx context.Context, conn Conn) error {
			for i, stmt := range statements {
				if _, err := conn.ExecContext(ctx, stmt); err != nil {
					return fmt.Errorf("storage: migration %d statement %d: %w", version, i, err)
				}
			}
			if _, err := conn.ExecContext(ctx,
				`INSERT INTO schema_migrations(version, applied_at) VALUES(?, ?)`,
				version, db.now()); err != nil {
				return fmt.Errorf("storage: record migration %d: %w", version, err)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (db *DB) ensureVersionTable(ctx context.Context) error {
	_, err := db.sql.ExecContext(ctx,
		`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`)
	if err != nil {
		return fmt.Errorf("storage: version table: %w", err)
	}
	return nil
}

func (db *DB) migratedVersion(ctx context.Context) (int, error) {
	var v *int
	err := db.sql.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_migrations`).Scan(&v)
	if err != nil {
		return 0, fmt.Errorf("storage: read version: %w", err)
	}
	if v == nil {
		return 0, nil
	}
	return *v, nil
}

// backupSeq orders backups written by this process within one second.
var backupSeq atomic.Uint64

// maybeBackup writes a consistent pre-upgrade copy next to the database.
// Copying the main file would miss uncheckpointed WAL content, so the
// backup goes through VACUUM INTO, which always produces a complete file.
// Missing files need no backup.
func (db *DB) maybeBackup() error {
	if strings.HasPrefix(db.path, ":memory:") {
		return nil
	}
	if _, err := os.Stat(db.path); err != nil {
		return nil
	}
	// The sequence keeps retries of the same second apart: VACUUM INTO
	// refuses to overwrite, so a repeated name would turn a transient
	// busy error into a permanent one.
	backup := fmt.Sprintf("%s.bak.%d.%d.%d", db.path, db.clock.Now().Unix(), os.Getpid(), backupSeq.Add(1))
	quoted := "'" + strings.ReplaceAll(backup, "'", "''") + "'"
	if _, err := db.sql.Exec(`VACUUM INTO ` + quoted); err != nil {
		return fmt.Errorf("storage: backup: %w", err)
	}
	if err := os.Chmod(backup, 0o600); err != nil {
		return fmt.Errorf("storage: backup perms: %w", err)
	}
	return nil
}

func loadMigration(version int) ([]string, error) {
	names, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return nil, fmt.Errorf("storage: list migrations: %w", err)
	}
	sort.Slice(names, func(i, j int) bool { return names[i].Name() < names[j].Name() })
	want := fmt.Sprintf("%04d_", version)
	for _, e := range names {
		if strings.HasPrefix(e.Name(), want) {
			data, err := migrationsFS.ReadFile("migrations/" + e.Name())
			if err != nil {
				return nil, fmt.Errorf("storage: read migration: %w", err)
			}
			var current strings.Builder
			var out []string
			flush := func() {
				if stmt := strings.TrimSpace(current.String()); stmt != "" {
					out = append(out, stmt)
				}
				current.Reset()
			}
			for _, line := range strings.Split(string(data), "\n") {
				if strings.TrimSpace(line) == splitMarker {
					flush()
					continue
				}
				current.WriteString(line)
				current.WriteString("\n")
			}
			flush()
			if len(out) == 0 {
				return nil, fmt.Errorf("storage: migration %s is empty", e.Name())
			}
			return out, nil
		}
	}
	return nil, fmt.Errorf("storage: migration %d not embedded", version)
}
