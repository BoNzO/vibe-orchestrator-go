package storage

import (
	"context"
	"embed"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// splitMarker separates statements; triggers contain semicolons, so a
// naive split on ";" would corrupt them.
const splitMarker = "-- migrate: split"

// currentVersion is the latest embedded migration version.
const currentVersion = 1

// Migrate brings the database to currentVersion. When an existing,
// non-empty database is behind, a timestamped backup copy is written
// next to it before anything is applied.
func (db *DB) Migrate(ctx context.Context) error {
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
	if err := db.maybeBackup(have); err != nil {
		return err
	}
	statements, err := loadMigration(currentVersion)
	if err != nil {
		return err
	}
	return db.Transact(ctx, func(ctx context.Context, conn Conn) error {
		for i, stmt := range statements {
			if _, err := conn.ExecContext(ctx, stmt); err != nil {
				return fmt.Errorf("storage: migration 1 statement %d: %w", i, err)
			}
		}
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO schema_migrations(version, applied_at) VALUES(?, ?)`,
			currentVersion, db.now()); err != nil {
			return fmt.Errorf("storage: record migration: %w", err)
		}
		return nil
	})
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

// maybeBackup copies a pre-existing, non-empty database file before
// upgrading it. Fresh files and :memory: databases are left alone.
func (db *DB) maybeBackup(_ int) error {
	if strings.HasPrefix(db.path, ":memory:") {
		return nil
	}
	fi, err := os.Stat(db.path)
	if err != nil || fi.Size() == 0 {
		return nil
	}
	backup := fmt.Sprintf("%s.bak.%d", db.path, db.clock.Now().Unix())
	src, err := os.Open(db.path)
	if err != nil {
		return fmt.Errorf("storage: open for backup: %w", err)
	}
	defer func() { _ = src.Close() }()
	dst, err := os.OpenFile(backup, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("storage: create backup: %w", err)
	}
	defer func() { _ = dst.Close() }()
	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("storage: backup copy: %w", err)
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
