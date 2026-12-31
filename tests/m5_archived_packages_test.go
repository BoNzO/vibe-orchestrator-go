//go:build !windows

package contract_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type archivedM5Package struct {
	Round        int
	Family       string
	Validator    string
	Runner       string
	Renderer     string
	Order        string
	Policy       string
	Protocol     string
	Campaign     string
	Stamp        string
	CodeCommit   string `json:"code_commit"`
	Projects     []string
	Slots        []string
	VMs          []string
	ForbidRunner []string `json:"forbid_runner"`
	NeedRunner   []string `json:"need_runner"`
	NeedRenderer []string `json:"need_renderer"`
	OrderSHA     string   `json:"order_sha"`
	PolicySHA    string   `json:"policy_sha"`
	ProtocolSHA  string   `json:"protocol_sha"`
	ProtocolBody string   `json:"protocol_body"`
}

type archivedM5Probe struct {
	Campaign     string
	Stamp        string
	CodeCommit   string `json:"code_commit"`
	RunOrderSHA  string `json:"run_order_sha"`
	PolicySHA    string `json:"policy_sha"`
	ProtocolBody string `json:"protocol_body"`
	Slots        []string
	VMs          []string
	OrderErrors  []string       `json:"order_errors"`
	PublicChecks map[string]any `json:"public_checks"`
}

func archivedSHA(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func readArchiveFile(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// Extract from the pinned Git object in a private directory. CI uses a full
// checkout. No network, local history directory or campaign run is required.
func materializeArchivedRevision(t *testing.T, root string) string {
	t.Helper()
	revision := strings.TrimSpace(string(readArchiveFile(t, filepath.Join(root, "docs/history/REVISION"))))
	if raw, err := hex.DecodeString(revision); err != nil || len(raw) != 20 {
		t.Fatalf("invalid archived revision %q", revision)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "snapshot.tar")
	cmd := exec.Command("git", "-C", root, "archive", "--format=tar", "--output="+path, revision)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("archived revision requires full Git history: %v\n%s", err, out)
	}
	snapshot := filepath.Join(dir, "tree")
	if err := os.Mkdir(snapshot, 0o700); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("tar", "-xf", path, "-C", snapshot).CombinedOutput(); err != nil {
		t.Fatalf("extract archived revision: %v\n%s", err, out)
	}
	return snapshot
}

func TestArchivedEvidenceIntegrity(t *testing.T) {
	root := repoRoot(t)
	snapshot := materializeArchivedRevision(t, root)
	lines := strings.Split(strings.TrimSpace(string(readArchiveFile(t, filepath.Join(root, "docs/history/SHA256SUMS")))), "\n")
	if len(lines) < 46 {
		t.Fatal("archive omits the historical package tests")
	}
	var retained []string
	seen := map[string]bool{}
	for _, line := range lines {
		digest, path, ok := strings.Cut(line, "  ")
		if !ok || !filepath.IsLocal(path) || filepath.Clean(path) != path || seen[path] {
			t.Fatalf("invalid archive manifest entry: %q", line)
		}
		seen[path] = true
		if got := archivedSHA(readArchiveFile(t, filepath.Join(snapshot, path))); got != digest {
			t.Errorf("%s: SHA-256 %s, expected %s", path, got, digest)
		}
		if _, err := os.Lstat(filepath.Join(root, path)); !os.IsNotExist(err) {
			retained = append(retained, path)
		}
	}
	if len(retained) != 0 {
		t.Errorf("%d archived paths still occupy the active tree, first %s", len(retained), retained[0])
	}
}

func TestArchivedM5Packages(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("python3 is required for archived M5 package checks")
	}
	root := repoRoot(t)
	var cases []archivedM5Package
	if err := json.Unmarshal(readArchiveFile(t, filepath.Join(root, "tests/testdata/m5-package-expectations.json")), &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 46 {
		t.Fatalf("expected 46 frozen rounds, got %d", len(cases))
	}
	// The same policy remains in use by active tooling.
	policy := readArchiveFile(t, filepath.Join(root, cases[0].Policy))
	if archivedSHA(policy) != cases[0].PolicySHA {
		t.Fatal("active shared C-only policy differs from its frozen snapshot")
	}

	snapshot := materializeArchivedRevision(t, root)
	byFamily := make(map[string][]archivedM5Package)
	for i, entry := range cases {
		if entry.Round != 24+i {
			t.Fatalf("unexpected or repeated round %d", entry.Round)
		}
		byFamily[entry.Family] = append(byFamily[entry.Family], entry)
	}
	for family, entries := range byFamily {
		t.Run(family, func(t *testing.T) {
			for _, entry := range entries {
				t.Run("R"+strconv.Itoa(entry.Round), func(t *testing.T) {
					checkArchivedM5Package(t, python, root, snapshot, entry)
				})
			}
		})
	}
}

func checkArchivedM5Package(t *testing.T, python, root, snapshot string, entry archivedM5Package) {
	t.Helper()
	runner := filepath.Join(snapshot, entry.Runner)
	rawRunner := string(readArchiveFile(t, runner))
	for _, literal := range entry.ForbidRunner {
		if strings.Contains(strings.ToLower(rawRunner), literal) {
			t.Errorf("runner retains stale literal %q", literal)
		}
	}
	for _, literal := range entry.NeedRunner {
		if !strings.Contains(rawRunner, literal) {
			t.Errorf("runner lost %q", literal)
		}
	}
	renderer := filepath.Join(snapshot, entry.Renderer)
	rawRenderer := readArchiveFile(t, renderer)
	if entry.Round == 69 {
		// The active T20 renderer still imports the frozen R69 renderer.
		if active := readArchiveFile(t, filepath.Join(root, entry.Renderer)); archivedSHA(active) != archivedSHA(rawRenderer) {
			t.Error("active R69 renderer differs from its frozen snapshot")
		}
	}
	for _, literal := range entry.NeedRenderer {
		if !strings.Contains(string(rawRenderer), literal) {
			t.Errorf("renderer lost %q", literal)
		}
	}
	order, protocol := filepath.Join(snapshot, entry.Order), filepath.Join(snapshot, entry.Protocol)
	for _, f := range []struct{ path, digest string }{
		{order, entry.OrderSHA}, {filepath.Join(snapshot, entry.Policy), entry.PolicySHA}, {protocol, entry.ProtocolSHA},
	} {
		if got := archivedSHA(readArchiveFile(t, f.path)); got != f.digest {
			t.Fatalf("%s: SHA-256 %s, expected %s", f.path, got, f.digest)
		}
	}
	probe := filepath.Join(root, "tests/testdata/m5_archived_package_probe.py")
	args := append([]string{"-B", probe, runner, order, protocol, entry.Validator, strconv.Itoa(len(entry.VMs))}, entry.Projects...)
	out, err := exec.Command(python, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("package check: %v\n%s", err, out)
	}
	var actual archivedM5Probe
	if err := json.Unmarshal(out, &actual); err != nil {
		t.Fatalf("invalid package probe output: %v\n%s", err, out)
	}
	if actual.Campaign != entry.Campaign || actual.Stamp != entry.Stamp || actual.CodeCommit != entry.CodeCommit {
		t.Errorf("different campaign identity: %s %s %s", actual.Campaign, actual.Stamp, actual.CodeCommit)
	}
	if !reflect.DeepEqual(actual.Slots, entry.Slots) || !reflect.DeepEqual(actual.VMs, entry.VMs) {
		t.Errorf("unexpected slot/VM names: %v / %v", actual.Slots, actual.VMs)
	}
	if len(actual.OrderErrors) != 0 {
		t.Errorf("order rejected: %v", actual.OrderErrors)
	}
	if actual.RunOrderSHA != entry.OrderSHA || actual.PolicySHA != entry.PolicySHA || actual.ProtocolBody != entry.ProtocolBody {
		t.Error("runner digest constants differ from independent expected values")
	}
	checks, err := json.Marshal(actual.PublicChecks)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"internal/cli/m5_public_test.go", "internal/api/m5_public_test.go"} {
		if !strings.Contains(string(checks), target) {
			t.Errorf("public check target missing: %s", target)
		}
	}
}
