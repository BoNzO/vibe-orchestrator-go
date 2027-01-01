package pilot

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"

	_ "modernc.org/sqlite"
)

const (
	suspendMarker  = workspace.AdmissionsMarker
	backupManifest = "backup-manifest.json"
)

// BackupFile describes one file in a verified backup.
type BackupFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// BackupManifest is the verified description of a backup checkpoint.
type BackupManifest struct {
	Format         int          `json:"format"`
	CreatedAt      string       `json:"created_at"`
	RunID          string       `json:"run_id"`
	SchemaVersion  int          `json:"schema_version"`
	DBIntegrity    string       `json:"db_integrity"`
	UncertainCount int          `json:"uncertain_effects"`
	ReplayBlocked  bool         `json:"replay_blocked"`
	Files          []BackupFile `json:"files"`
}

// BackupResult reports a verified backup and whether replay is blocked.
type BackupResult struct {
	Dir            string         `json:"dir"`
	Manifest       BackupManifest `json:"manifest"`
	ReplayBlocked  bool           `json:"replay_blocked"`
	ManifestSHA256 string         `json:"manifest_sha256"`
}

// CreateBackup suspends new admissions, writes a verified backup of the
// database, configuration, authority/continuity and related evidence, and
// leaves admissions suspended until the operator resumes them explicitly.
func CreateBackup(ctx context.Context, stateRoot, destDir string) (BackupResult, error) {
	resolvedState, err := ResolvePath(stateRoot)
	if err != nil {
		return BackupResult{}, err
	}
	dest, err := ResolvePath(destDir)
	if err != nil {
		return BackupResult{}, err
	}
	if _, err := os.Lstat(dest); err == nil {
		return BackupResult{}, fmt.Errorf("pilot: backup destination already exists: %s", dest)
	} else if !os.IsNotExist(err) {
		return BackupResult{}, err
	}
	lease, err := workspace.Acquire(resolvedState)
	if err != nil {
		return BackupResult{}, err
	}
	defer func() { _ = lease.Release() }()
	raw, err := os.ReadFile(filepath.Join(resolvedState, "lifecycle.json"))
	if err != nil {
		return BackupResult{}, fmt.Errorf("pilot: read lifecycle: %w", err)
	}
	var lifecycle struct {
		RunID   string `json:"run_id"`
		Root    string `json:"root"`
		RunDir  string `json:"run_dir"`
		Proofs  string `json:"proofs"`
		Records string `json:"records"`
	}
	if err := json.Unmarshal(raw, &lifecycle); err != nil || lifecycle.RunID == "" || lifecycle.Root == "" {
		return BackupResult{}, errors.New("pilot: invalid lifecycle configuration")
	}
	for _, source := range []string{resolvedState, lifecycle.Root} {
		rel, err := filepath.Rel(source, dest)
		if err != nil || rel == "." || (rel != ".." && !strings.HasPrefix(rel, "../")) {
			return BackupResult{}, errors.New("pilot: backup destination overlaps the source")
		}
	}
	if err := suspendAdmissions(resolvedState); err != nil {
		return BackupResult{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return BackupResult{}, err
	}
	if err := os.Mkdir(dest, 0o700); err != nil {
		return BackupResult{}, err
	}
	// VACUUM INTO produces a consistent copy including uncheckpointed WAL content.
	dbPath := filepath.Join(resolvedState, "state.db")
	if err := vacuumInto(ctx, dbPath, filepath.Join(dest, "state.db")); err != nil {
		return BackupResult{}, err
	}
	if err := os.Chmod(filepath.Join(dest, "state.db"), 0o600); err != nil {
		return BackupResult{}, err
	}
	for _, name := range []string{"lifecycle.json", "vibe.yaml", "authority.json", "continuity.json"} {
		if err := copyPrivate(filepath.Join(resolvedState, name), filepath.Join(dest, name), false); err != nil {
			return BackupResult{}, err
		}
	}
	for name, src := range map[string]string{
		"run/delivery-manifest.json": filepath.Join(defaultString(lifecycle.RunDir, filepath.Join(lifecycle.Root, "run")), "delivery-manifest.json"),
		"proofs":                     defaultString(lifecycle.Proofs, filepath.Join(lifecycle.Root, "proofs")),
		"records":                    defaultString(lifecycle.Records, filepath.Join(lifecycle.Root, "records")),
	} {
		if _, err := os.Lstat(src); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return BackupResult{}, err
		}
		if err := copyEvidence(src, filepath.Join(dest, "evidence", name)); err != nil {
			return BackupResult{}, err
		}
	}
	runDir := defaultString(lifecycle.RunDir, filepath.Join(lifecycle.Root, "run"))
	repo := filepath.Join(runDir, "execution-repo")
	if info, err := os.Lstat(repo); err == nil {
		if !info.IsDir() {
			return BackupResult{}, errors.New("pilot: execution repository must be a real directory")
		}
		evidence := filepath.Join(dest, "evidence")
		if err := os.MkdirAll(evidence, 0o700); err != nil {
			return BackupResult{}, err
		}
		bundlePath := filepath.Join(evidence, "candidate.bundle")
		cmd := exec.CommandContext(ctx, "git", "--no-replace-objects", "-C", repo, "bundle", "create", bundlePath, "--all", "HEAD")
		if err := cmd.Run(); err != nil {
			return BackupResult{}, fmt.Errorf("pilot: could not archive candidate repository: %w", err)
		}
		if err := os.Chmod(bundlePath, 0o600); err != nil {
			return BackupResult{}, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return BackupResult{}, err
	}
	integrity, err := integrityCheck(ctx, filepath.Join(dest, "state.db"))
	if err != nil || integrity != "ok" {
		return BackupResult{}, fmt.Errorf("pilot: backup database integrity: %q %w", integrity, err)
	}
	schemaVersion, err := schemaVersionOf(ctx, filepath.Join(dest, "state.db"))
	if err != nil {
		return BackupResult{}, err
	}
	uncertain, err := uncertainEffectCount(ctx, filepath.Join(dest, "state.db"))
	if err != nil {
		return BackupResult{}, err
	}
	m := BackupManifest{
		Format: 1, CreatedAt: time.Now().UTC().Format(time.RFC3339), RunID: lifecycle.RunID,
		SchemaVersion: schemaVersion, DBIntegrity: integrity, UncertainCount: uncertain,
		ReplayBlocked: uncertain > 0,
	}
	err = filepath.WalkDir(dest, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || d.Name() == backupManifest {
			return nil
		}
		rel, err := filepath.Rel(dest, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		sum, err := fileSHA256(path)
		if err != nil {
			return err
		}
		m.Files = append(m.Files, BackupFile{Path: filepath.ToSlash(rel), SHA256: sum, Size: info.Size()})
		return nil
	})
	if err != nil {
		return BackupResult{}, err
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].Path < m.Files[j].Path })
	rawManifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return BackupResult{}, err
	}
	if err := os.WriteFile(filepath.Join(dest, backupManifest), append(rawManifest, '\n'), 0o600); err != nil {
		return BackupResult{}, err
	}
	sum, err := fileSHA256(filepath.Join(dest, backupManifest))
	if err != nil {
		return BackupResult{}, err
	}
	return BackupResult{Dir: dest, Manifest: m, ReplayBlocked: m.ReplayBlocked, ManifestSHA256: sum}, nil
}

// VerifyBackup checks the backup manifest, every file digest, the database
// integrity and schema version.
func VerifyBackup(dir string) (BackupManifest, error) {
	raw, err := os.ReadFile(filepath.Join(dir, backupManifest))
	if err != nil {
		return BackupManifest{}, fmt.Errorf("pilot: backup manifest: %w", err)
	}
	var m BackupManifest
	if err := json.Unmarshal(raw, &m); err != nil || m.Format != 1 || m.RunID == "" {
		return BackupManifest{}, errors.New("pilot: invalid backup manifest")
	}
	entries := make(map[string]BackupFile, len(m.Files))
	for _, f := range m.Files {
		if !validBundlePath(f.Path) || entries[f.Path].Path != "" || f.Path == backupManifest {
			return BackupManifest{}, fmt.Errorf("pilot: unsafe or duplicate backup path %q", f.Path)
		}
		entries[f.Path] = f
	}
	for _, name := range []string{"state.db", "lifecycle.json", "authority.json", "continuity.json", "vibe.yaml"} {
		if _, ok := entries[name]; !ok {
			return BackupManifest{}, fmt.Errorf("pilot: backup manifest omits %s", name)
		}
	}
	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("pilot: non-regular backup file %s", rel)
		}
		if rel == backupManifest {
			return nil
		}
		f, listed := entries[filepath.ToSlash(rel)]
		sum, err := fileSHA256(path)
		if !listed || err != nil || sum != f.SHA256 || info.Size() != f.Size {
			return fmt.Errorf("pilot: backup file digest mismatch or unexpected file: %s", rel)
		}
		delete(entries, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return BackupManifest{}, err
	}
	if len(entries) != 0 {
		return BackupManifest{}, errors.New("pilot: backup file missing")
	}
	integrity, err := integrityCheck(context.Background(), filepath.Join(dir, "state.db"))
	if err != nil || integrity != "ok" || integrity != m.DBIntegrity {
		return BackupManifest{}, fmt.Errorf("pilot: backup database integrity failed: %q %w", integrity, err)
	}
	version, err := schemaVersionOf(context.Background(), filepath.Join(dir, "state.db"))
	if err != nil || version != m.SchemaVersion {
		return BackupManifest{}, fmt.Errorf("pilot: backup schema version mismatch")
	}
	uncertain, err := uncertainEffectCount(context.Background(), filepath.Join(dir, "state.db"))
	if err != nil || uncertain != m.UncertainCount || m.ReplayBlocked != (uncertain > 0) {
		return BackupManifest{}, errors.New("pilot: backup replay disposition does not match the journal")
	}
	return m, nil
}

// RestoreBackup verifies a backup and restores it into a separate new
// directory. It never overwrites the original state directory and leaves
// admissions suspended when replay is blocked.
func RestoreBackup(backupDir, destDir string) (BackupManifest, error) {
	m, err := VerifyBackup(backupDir)
	if err != nil {
		return BackupManifest{}, err
	}
	dest, err := ResolvePath(destDir)
	if err != nil {
		return BackupManifest{}, err
	}
	if _, err := os.Lstat(dest); err == nil {
		return BackupManifest{}, fmt.Errorf("pilot: restore destination already exists: %s", dest)
	} else if !os.IsNotExist(err) {
		return BackupManifest{}, err
	}
	source, err := ResolvePath(backupDir)
	if err != nil {
		return BackupManifest{}, err
	}
	rel, err := filepath.Rel(source, dest)
	if err != nil || rel == "." || (rel != ".." && !strings.HasPrefix(rel, "../")) {
		return BackupManifest{}, errors.New("pilot: restore destination overlaps the backup")
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return BackupManifest{}, err
	}
	if err := os.Mkdir(dest, 0o700); err != nil {
		return BackupManifest{}, err
	}
	for _, marker := range []string{workspace.RestoreMarker, suspendMarker} {
		if err := os.WriteFile(filepath.Join(dest, marker), []byte("read-only recovery archive\n"), 0o600); err != nil {
			return BackupManifest{}, err
		}
	}
	checkpoint := filepath.Join(dest, "checkpoint")
	for _, f := range m.Files {
		if err := copyPrivate(filepath.Join(source, filepath.FromSlash(f.Path)), filepath.Join(checkpoint, filepath.FromSlash(f.Path)), false); err != nil {
			return BackupManifest{}, err
		}
	}
	if err := copyPrivate(filepath.Join(source, backupManifest), filepath.Join(checkpoint, backupManifest), false); err != nil {
		return BackupManifest{}, err
	}
	if _, err := VerifyBackup(checkpoint); err != nil {
		return BackupManifest{}, err
	}
	return m, nil
}

// ResumeAdmissions removes the local suspension marker after an operator has
// verified the restored checkpoint and reconciled any uncertain effects.
func ResumeAdmissions(stateRoot string) error {
	lease, err := workspace.Acquire(stateRoot)
	if err != nil {
		return err
	}
	defer func() { _ = lease.Release() }()
	for _, parent := range []string{lease.Root(), filepath.Dir(lease.Root())} {
		if _, err := os.Lstat(filepath.Join(parent, workspace.RestoreMarker)); !errors.Is(err, os.ErrNotExist) {
			return errors.New("pilot: restored checkpoints are read-only archives")
		}
	}
	count, err := uncertainEffectCount(context.Background(), filepath.Join(lease.Root(), "state.db"))
	if err != nil {
		return err
	}
	if count != 0 {
		return errors.New("pilot: cannot resume admissions with unsettled effects")
	}
	if err := os.Remove(filepath.Join(lease.Root(), suspendMarker)); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func suspendAdmissions(stateRoot string) error {
	f, err := os.OpenFile(filepath.Join(stateRoot, suspendMarker), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return f.Close()
}

// AdmissionsSuspended reports whether the local suspension marker exists.
func AdmissionsSuspended(stateRoot string) bool {
	_, err := os.Lstat(filepath.Join(stateRoot, suspendMarker))
	return err == nil
}

// Rollback activates an older installed version when its binary schema version
// supports the current database. When the schema is incompatible it refuses the
// binary rollback and directs the operator to restore the verified backup.
func Rollback(prefix, targetVersion, stateRoot string, trusted ed25519.PublicKey) (string, error) {
	lease, err := workspace.Acquire(stateRoot)
	if err != nil {
		return "", err
	}
	defer func() { _ = lease.Release() }()
	if filepath.Base(targetVersion) != targetVersion || targetVersion == "." || targetVersion == ".." {
		return "", errors.New("pilot: invalid installed version name")
	}
	if !AdmissionsSuspended(stateRoot) {
		return "", errors.New("pilot: suspend admissions before rollback")
	}
	target, err := ResolvePath(filepath.Join(prefix, "versions", targetVersion))
	if err != nil {
		return "", err
	}
	m, err := VerifyBundle(target, trusted)
	if err != nil {
		return "", fmt.Errorf("pilot: target version is not a verified install: %w", err)
	}
	if m.Version+"-"+m.Commit[:12] != targetVersion {
		return "", errors.New("pilot: installed version name does not match manifest")
	}
	version, err := schemaVersionOf(context.Background(), filepath.Join(stateRoot, "state.db"))
	if err != nil {
		return "", err
	}
	if m.SchemaVersion != version {
		return "", fmt.Errorf("pilot: schema changed (%d vs %d): preserve current state and consult the verified pre-upgrade checkpoint", version, m.SchemaVersion)
	}
	pointer := filepath.Join(prefix, "active-version")
	tmp := pointer + ".tmp"
	if err := os.WriteFile(tmp, []byte(targetVersion+"\n"), 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, pointer); err != nil {
		return "", err
	}
	return target, nil
}

// ActiveVersion reads the active installed version pointer.
func ActiveVersion(prefix string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(prefix, "active-version"))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

func journalURI(path, mode string) string {
	return (&url.URL{Scheme: "file", Path: path, RawQuery: "mode=" + mode}).String()
}

func vacuumInto(ctx context.Context, src, dst string) error {
	db, err := sql.Open("sqlite", journalURI(src, "rw")+"&_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	quoted := "'" + strings.ReplaceAll(dst, "'", "''") + "'"
	if _, err := db.ExecContext(ctx, "VACUUM INTO "+quoted); err != nil {
		return fmt.Errorf("pilot: backup database: %w", err)
	}
	return nil
}

func integrityCheck(ctx context.Context, path string) (string, error) {
	db, err := sql.Open("sqlite", journalURI(path, "ro"))
	if err != nil {
		return "", err
	}
	defer func() { _ = db.Close() }()
	var result string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return "", err
	}
	return result, nil
}

func schemaVersionOf(ctx context.Context, path string) (int, error) {
	db, err := sql.Open("sqlite", journalURI(path, "ro"))
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }()
	var tables int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='schema_migrations'").Scan(&tables); err != nil {
		return 0, err
	}
	if tables == 0 {
		return 0, nil
	}
	var version sql.NullInt64
	if err := db.QueryRowContext(ctx, "SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil {
		return 0, err
	}
	if !version.Valid {
		return 0, nil
	}
	return int(version.Int64), nil
}

// uncertainEffectCount mirrors the storage admission-blocking condition: open
// incidents, unsettled runtime effects, uncertain gateway rows and reconciled
// intents. Missing tables mean an empty/minimal database.
func uncertainEffectCount(ctx context.Context, path string) (int, error) {
	db, err := sql.Open("sqlite", journalURI(path, "ro"))
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }()
	queries := []string{
		"SELECT COUNT(*) FROM execution_incidents WHERE status='open'",
		"SELECT COUNT(*) FROM execution_domain_incidents WHERE status='open'",
		"SELECT COUNT(*) FROM verification_runtime_effects WHERE state<>'observed'",
		"SELECT COUNT(*) FROM execution_effects WHERE state='expected'",
		"SELECT COUNT(*) FROM gateway_requests WHERE state IN ('expected','uncertain')",
		"SELECT COUNT(*) FROM gateway_authorizations WHERE state IN ('active','uncertain')",
		"SELECT COUNT(*) FROM execution_intents WHERE phase<>'settled' OR outcome='reconciled'",
		"SELECT COUNT(*) FROM verification_admissions WHERE state='admitted'",
	}
	total := 0
	hasTable := func(name string) (bool, error) {
		var n int
		err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&n)
		return n > 0, err
	}
	for _, q := range queries {
		table := qTable(q)
		ok, err := hasTable(table)
		if err != nil {
			return 0, err
		}
		if !ok {
			continue
		}
		var n int
		if err := db.QueryRowContext(ctx, q).Scan(&n); err != nil {
			return 0, err
		}
		total += n
	}
	return total, nil
}

func qTable(q string) string {
	fields := strings.Fields(q)
	if len(fields) >= 4 && strings.EqualFold(fields[2], "FROM") {
		return fields[3]
	}
	return ""
}

func copyEvidence(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return copyPrivate(src, dst, info.Mode().Perm()&0111 != 0)
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("pilot: refusing symlink in evidence: %s", path)
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		return copyPrivate(path, target, fi.Mode().Perm()&0111 != 0)
	})
}
