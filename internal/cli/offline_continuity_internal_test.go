package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func continuityDB(t *testing.T, path string) *storage.DB {
	t.Helper()
	db, err := storage.Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestContinuityRegistryBlocksWhileAnyJournalUnresolved(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "authority")
	dbPath := filepath.Join(dir, "a.db")
	db := continuityDB(t, dbPath)
	defer func() { _ = db.Close() }()
	if err := os.MkdirAll(domainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	if blocked, _ := blocksRunPlan(mustContinuity(t, continuityPath(domainRoot))); blocked {
		t.Fatal("empty registry blocked")
	}
	token, err := markActive(domainRoot, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if blocked, _ := blocksRunPlan(mustContinuity(t, continuityPath(domainRoot))); !blocked {
		t.Fatal("active journal did not block")
	}
	if err := finalizeContinuity(domainRoot, dbPath, db, token); err != nil {
		t.Fatal(err)
	}
	if blocked, _ := blocksRunPlan(mustContinuity(t, continuityPath(domainRoot))); blocked {
		t.Fatal("clean journal blocked")
	}
	if _, err := db.QuarantineDomain(context.Background(), "manual", "unresolved"); err != nil {
		t.Fatal(err)
	}
	token, err = markActive(domainRoot, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := finalizeContinuity(domainRoot, dbPath, db, token); err != nil {
		t.Fatal(err)
	}
	if blocked, _ := blocksRunPlan(mustContinuity(t, continuityPath(domainRoot))); !blocked {
		t.Fatal("unresolved journal did not block")
	}
	info, err := os.Stat(continuityPath(domainRoot))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("registry mode: %v %v", info, err)
	}
}

func mustContinuity(t *testing.T, path string) continuityRegistry {
	t.Helper()
	reg, err := loadContinuity(path)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestContinuityRegistryRejectsUnsafeOrCorruptState(t *testing.T) {
	dir := t.TempDir()
	unsafe := filepath.Join(dir, "unsafe.json")
	if err := os.WriteFile(unsafe, []byte(`{"version":1,"domains":[]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadContinuity(unsafe); err == nil {
		t.Fatal("group/world-readable registry accepted")
	}
	corrupt := filepath.Join(dir, "corrupt.json")
	if err := os.WriteFile(corrupt, []byte(`not-json`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadContinuity(corrupt); err == nil {
		t.Fatal("corrupt registry accepted")
	}
	relative := filepath.Join(dir, "relative.json")
	if err := os.WriteFile(relative, []byte(`{"version":1,"domains":[{"db":"relative","status":"unresolved"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadContinuity(relative); err == nil {
		t.Fatal("relative journal entry accepted")
	}
}

func TestJournalUnresolvedTracksAdmissionState(t *testing.T) {
	ctx := context.Background()
	db := continuityDB(t, filepath.Join(t.TempDir(), "state.db"))
	defer func() { _ = db.Close() }()
	if unresolved, err := journalUnresolved(ctx, db); err != nil || unresolved {
		t.Fatalf("fresh journal reported unresolved: %v %v", unresolved, err)
	}
	if _, err := db.QuarantineDomain(ctx, "manual", "unresolved"); err != nil {
		t.Fatal(err)
	}
	if unresolved, err := journalUnresolved(ctx, db); err != nil || !unresolved {
		t.Fatalf("open domain incident not unresolved: %v %v", unresolved, err)
	}
}

func TestContainRefusesCleanJournal(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(root, "state.db")
	db := continuityDB(t, dbPath)
	_ = db.Close()
	domainRoot := filepath.Join(root, "authority")
	if err := os.MkdirAll(domainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	c := &command{out: &strings.Builder{}, err: &strings.Builder{}, offlineDomainRoot: domainRoot}
	if code := c.runOfflineContain(dbPath, domainRoot); code == ExitOK {
		t.Fatal("contain accepted a clean journal")
	}
	if _, err := os.Stat(continuityPath(domainRoot)); !os.IsNotExist(err) {
		t.Fatalf("contain wrote a registry for a clean journal: %v", err)
	}
}

func TestContinuityConcurrentUpdatesDoNotLoseEntries(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "authority")
	if err := os.MkdirAll(domainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	const n = 8
	paths := make([]string, n)
	for i := 0; i < n; i++ {
		paths[i] = filepath.Join(dir, "db"+string(rune('a'+i))+".db")
		db := continuityDB(t, paths[i])
		_ = db.Close()
	}
	done := make(chan error, n)
	for i := 0; i < n; i++ {
		go func(p string) {
			_, err := markActive(domainRoot, p)
			done <- err
		}(paths[i])
	}
	for i := 0; i < n; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	reg := mustContinuity(t, continuityPath(domainRoot))
	if len(reg.Domains) != n {
		t.Fatalf("lost concurrent updates: %d entries, want %d", len(reg.Domains), n)
	}
	for _, e := range reg.Domains {
		if e.Status != "active" {
			t.Fatalf("entry not active: %+v", e)
		}
	}
}

func TestContainConcurrentWithAdmissionKeepsBlock(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "authority")
	if err := os.MkdirAll(domainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	quarantined := filepath.Join(dir, "quarantined.db")
	qdb := continuityDB(t, quarantined)
	if _, err := qdb.QuarantineDomain(context.Background(), "manual", "unresolved"); err != nil {
		t.Fatal(err)
	}
	_ = qdb.Close()
	fresh := filepath.Join(dir, "fresh.db")
	fdb := continuityDB(t, fresh)
	defer func() { _ = fdb.Close() }()
	done := make(chan struct{}, 2)
	go func() {
		_, _ = containJournal(domainRoot, quarantined)
		done <- struct{}{}
	}()
	go func() {
		_, _ = admitRunPlan(domainRoot, fresh)
		done <- struct{}{}
	}()
	<-done
	<-done
	reg := mustContinuity(t, continuityPath(domainRoot))
	blocked, _ := blocksRunPlan(reg)
	if !blocked {
		t.Fatalf("concurrent contain lost the block: %+v", reg)
	}
	found := false
	for _, e := range reg.Domains {
		if e.DB == quarantined && e.Status == "unresolved" {
			found = true
		}
	}
	if !found {
		t.Fatalf("contain entry missing after concurrent admission: %+v", reg)
	}
}

func TestContainConcurrentWithFinalizeKeepsBlock(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "authority")
	if err := os.MkdirAll(domainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, "unresolved.db")
	db := continuityDB(t, dbPath)
	defer func() { _ = db.Close() }()
	if _, err := db.QuarantineDomain(context.Background(), "manual", "unresolved"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(context.Background(), "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		t.Fatal(err)
	}
	token, err := markActive(domainRoot, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 2)
	go func() { _, err := containJournal(domainRoot, dbPath); done <- err }()
	go func() { done <- finalizeContinuity(domainRoot, dbPath, db, token) }()
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if blocked, _ := blocksRunPlan(mustContinuity(t, continuityPath(domainRoot))); !blocked {
		t.Fatal("contain/finalize race lost the unresolved block")
	}
}

func TestJournalReplacementCannotClearBlock(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "authority")
	if err := os.MkdirAll(domainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, "journal.db")
	first := continuityDB(t, dbPath)
	if _, err := first.QuarantineDomain(context.Background(), "manual", "unresolved"); err != nil {
		t.Fatal(err)
	}
	if _, err := first.ExecContext(context.Background(), "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		t.Fatal(err)
	}
	_ = first.Close()
	if _, err := containJournal(domainRoot, dbPath); err != nil {
		t.Fatal(err)
	}
	// Keep the old inode allocated while the replacement is created. Linux
	// may otherwise reuse its number immediately and hide the replacement.
	old, err := os.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = old.Close() }()
	for _, suffix := range []string{"", "-wal", "-shm"} {
		_ = os.Remove(dbPath + suffix)
	}
	second := continuityDB(t, dbPath)
	token, err := markActive(domainRoot, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := finalizeContinuity(domainRoot, dbPath, second, token); err != nil {
		t.Fatal(err)
	}
	_ = second.Close()
	reg := mustContinuity(t, continuityPath(domainRoot))
	blocked, _ := blocksRunPlan(reg)
	unresolved := 0
	for _, e := range reg.Domains {
		if e.DB == dbPath && e.Status == "unresolved" {
			unresolved++
		}
	}
	if !blocked || unresolved == 0 {
		t.Fatalf("journal replacement cleared the block: %+v", reg)
	}
}

func TestResetAfterKillLeavesActiveBlock(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "authority")
	if err := os.MkdirAll(domainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	crashed := filepath.Join(dir, "crashed.db")
	db := continuityDB(t, crashed)
	if _, err := markActive(domainRoot, crashed); err != nil {
		t.Fatal(err)
	}
	_ = db.Close() // no finalizer: simulates SIGKILL after the active mark
	if err := os.RemoveAll(domainRoot); err != nil {
		t.Fatal(err)
	}
	fresh := filepath.Join(dir, "fresh.db")
	fdb := continuityDB(t, fresh)
	defer func() { _ = fdb.Close() }()
	if _, err := admitRunPlan(domainRoot, fresh); err == nil {
		t.Fatal("reset after a crash bypassed the active block")
	}
}

func TestContinuityCrashAtomicReplace(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "authority")
	if err := os.MkdirAll(domainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, "kept.db")
	db := continuityDB(t, dbPath)
	if _, err := db.QuarantineDomain(context.Background(), "manual", "unresolved"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if _, err := containJournal(domainRoot, dbPath); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "temp-written")
	child := exec.Command(os.Args[0], "-test.run=^TestContinuityCrashChild$")
	child.Env = append(os.Environ(), "VIBE_CONTINUITY_CRASH_ROOT="+domainRoot, "VIBE_CONTINUITY_CRASH_MARKER="+marker)
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child did not reach the pre-rename seam")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = child.Wait()
	reg, err := loadContinuity(continuityPath(domainRoot))
	if err != nil {
		t.Fatalf("registry corrupted by SIGKILL: %v", err)
	}
	blocked, _ := blocksRunPlan(reg)
	if !blocked {
		t.Fatalf("SIGKILL during update lost the block: %+v", reg)
	}
	for _, e := range reg.Domains {
		if e.DB == filepath.Join(dir, "phantom.db") {
			t.Fatal("partially applied update survived the rename crash")
		}
	}
}

func TestContinuityCrashChild(t *testing.T) {
	root := os.Getenv("VIBE_CONTINUITY_CRASH_ROOT")
	if root == "" {
		t.Skip("crash child")
	}
	marker := os.Getenv("VIBE_CONTINUITY_CRASH_MARKER")
	reg, err := loadContinuity(continuityPath(root))
	if err != nil {
		t.Fatal(err)
	}
	reg.Domains = append(reg.Domains, continuityEntry{DB: filepath.Join(filepath.Dir(root), "phantom.db"), Dev: 1, Ino: 1, Status: "clean"})
	continuityBeforeRename = func() {
		_ = os.WriteFile(marker, []byte("1"), 0600)
		time.Sleep(time.Hour)
	}
	if err := saveContinuity(continuityPath(root), reg); err != nil {
		t.Fatal(err)
	}
}

func TestContainReadOnlyDoesNotTouchJournal(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "authority")
	if err := os.MkdirAll(domainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, "journal.db")
	db := continuityDB(t, dbPath)
	if _, err := db.QuarantineDomain(context.Background(), "manual", "unresolved"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(context.Background(), "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	beforeInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	beforeSum := sha256.Sum256(mustRead(t, dbPath))
	beforeSidecars := sidecars(t, dbPath)
	if _, err := containJournal(domainRoot, dbPath); err != nil {
		t.Fatal(err)
	}
	afterInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	afterSum := sha256.Sum256(mustRead(t, dbPath))
	if afterInfo.ModTime() != beforeInfo.ModTime() || afterInfo.Size() != beforeInfo.Size() || hex.EncodeToString(afterSum[:]) != hex.EncodeToString(beforeSum[:]) {
		t.Fatal("read-only containment modified the journal")
	}
	if strings.Join(sidecars(t, dbPath), ",") != strings.Join(beforeSidecars, ",") {
		t.Fatalf("read-only containment created sidecars: %v -> %v", beforeSidecars, sidecars(t, dbPath))
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func sidecars(t *testing.T, dbPath string) []string {
	t.Helper()
	var out []string
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(dbPath + suffix); err == nil {
			out = append(out, suffix)
		}
	}
	sort.Strings(out)
	return out
}

func TestContainPendingWALIsConservative(t *testing.T) {
	dir := t.TempDir()
	domainRoot := filepath.Join(dir, "authority")
	if err := os.MkdirAll(domainRoot, 0700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, "pending-wal.db")
	db := continuityDB(t, dbPath)
	defer func() { _ = db.Close() }()
	if _, err := db.QuarantineDomain(context.Background(), "manual", "unresolved"); err != nil {
		t.Fatal(err)
	}
	walInfo, err := os.Stat(dbPath + "-wal")
	if err != nil || walInfo.Size() == 0 {
		t.Fatalf("fixture has no pending WAL: %v %v", walInfo, err)
	}
	// A block already registered from the live journal must survive.
	token, err := markActive(domainRoot, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := finalizeContinuity(domainRoot, dbPath, db, token); err != nil {
		t.Fatal(err)
	}
	if blocked, _ := blocksRunPlan(mustContinuity(t, continuityPath(domainRoot))); !blocked {
		t.Fatal("fixture did not start from an unresolved block")
	}
	mainBefore := sha256.Sum256(mustRead(t, dbPath))
	mainInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	walBefore := sha256.Sum256(mustRead(t, dbPath+"-wal"))
	walInfoBefore, err := os.Stat(dbPath + "-wal")
	if err != nil {
		t.Fatal(err)
	}
	sidecarsBefore := sidecars(t, dbPath)

	if _, err := storage.OpenReadOnly(dbPath); !errors.Is(err, storage.ErrJournalWALPending) {
		t.Fatalf("read-only open accepted a pending WAL: %v", err)
	}
	conservative, err := containJournal(domainRoot, dbPath)
	if err != nil || !conservative {
		t.Fatalf("contain was not conservative: conservative=%v err=%v", conservative, err)
	}
	if blocked, _ := blocksRunPlan(mustContinuity(t, continuityPath(domainRoot))); !blocked {
		t.Fatal("conservative containment lost the unresolved block")
	}
	mainAfter := sha256.Sum256(mustRead(t, dbPath))
	mainInfoAfter, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	walAfter := sha256.Sum256(mustRead(t, dbPath+"-wal"))
	walInfoAfter, err := os.Stat(dbPath + "-wal")
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(mainAfter[:]) != hex.EncodeToString(mainBefore[:]) || mainInfoAfter.ModTime() != mainInfo.ModTime() || mainInfoAfter.Size() != mainInfo.Size() {
		t.Fatal("contain modified the main journal")
	}
	if hex.EncodeToString(walAfter[:]) != hex.EncodeToString(walBefore[:]) || walInfoAfter.ModTime() != walInfoBefore.ModTime() || walInfoAfter.Size() != walInfoBefore.Size() {
		t.Fatal("contain modified the WAL")
	}
	if strings.Join(sidecars(t, dbPath), ",") != strings.Join(sidecarsBefore, ",") {
		t.Fatalf("contain changed sidecars: %v -> %v", sidecarsBefore, sidecars(t, dbPath))
	}
	if unresolved, uerr := journalUnresolved(context.Background(), db); uerr != nil || !unresolved {
		t.Fatalf("live journal lost its unresolved state: %v %v", unresolved, uerr)
	}
}

func TestReadOnlySnapshotDetectsWALAppearingAfterOpen(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "late-wal.db")
	db := continuityDB(t, dbPath)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	ro, err := storage.OpenReadOnly(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()
	if err := ro.ReadOnlyUnchanged(); err != nil {
		t.Fatalf("clean snapshot changed before query: %v", err)
	}
	mainBefore := sha256.Sum256(mustRead(t, dbPath))
	if err := os.WriteFile(dbPath+"-wal", []byte("unconsolidated unresolved state"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ro.ReadOnlyUnchanged(); !errors.Is(err, storage.ErrJournalWALPending) {
		t.Fatalf("late WAL not detected: %v", err)
	}
	if sha256.Sum256(mustRead(t, dbPath)) != mainBefore {
		t.Fatal("snapshot check modified the main journal")
	}
}
