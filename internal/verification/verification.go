// Package verification implements owner-controlled acceptance criteria, a
// trusted verification policy, disposable candidate verification and
// manifest-bound evidence. It never executes on the host: the runner takes a
// Runtime and the only shipped runtime in M3 is the synthetic fake; the real
// Podman boundary is blocked by M2 and is not emulated here.
package verification

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"
)

const SchemaVersion = 1

// FunctionalBindingVersion is the only supported version of the explicit
// requirement -> behavioral check binding contract. Legacy policies that omit
// the contract remain readable and grant no functional coverage.
const FunctionalBindingVersion = 1

// ActorOwner is the only actor allowed to change acceptance criteria, the
// trusted policy or record a material decision.
const ActorOwner = "owner"

const (
	StatusPassed = "passed"
	StatusFailed = "failed"
	// ScopeTask verifies one task attempt; ScopeRun verifies the integrated
	// candidate before completion.
	ScopeTask = "task"
	ScopeRun  = "run"
)

var (
	ErrNotAuthorized = errors.New("verification: owner authorization required")
	ErrNoCriteria    = errors.New("verification: no acceptance criteria")
	ErrNoPolicy      = errors.New("verification: no trusted policy")
	ErrNoManifest    = errors.New("verification: no manifest")
	ErrCorrupt       = errors.New("verification: manifest evidence corrupted")
	ErrNotApplicable = errors.New("verification: evidence not applicable")
	ErrStale         = errors.New("verification: evidence is stale")
	ErrChecksFailed  = errors.New("verification: mandatory checks failed")
)

// Criterion is one owner-controlled acceptance requirement. Mandatory
// criteria cannot be satisfied by a waiver.
type Criterion struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Mandatory bool   `json:"mandatory"`
}

// Criteria is one immutable version of the acceptance criteria for a run.
type Criteria struct {
	Version      int         `json:"version"`
	Requirements []Criterion `json:"requirements"`
}

// CriteriaVersion is the stored criteria together with its canonical hash.
type CriteriaVersion struct {
	Criteria Criteria
	Hash     string
}

// Check is one trusted verification step. Covers names the criteria the
// check provides evidence for.
type Check struct {
	ID             string   `json:"id"`
	Command        []string `json:"command"`
	Mandatory      bool     `json:"mandatory"`
	TimeoutSeconds int      `json:"timeout_seconds,omitempty"`
	MaxOutputBytes int64    `json:"max_output_bytes,omitempty"`
	Covers         []string `json:"covers,omitempty"`
	// Scope selects task-time or run-final checks. Empty means both.
	Scope string `json:"scope,omitempty"`
}

// FunctionalBinding explicitly binds one PRD requirement to one authorized
// behavioral check and one named test in a public protected test file. It is
// independent from Covers (owner acceptance criteria): no C1 -> FR mapping is
// ever inferred.
type FunctionalBinding struct {
	RequirementID string `json:"requirement_id"`
	CheckID       string `json:"check_id"`
	TestFile      string `json:"test_file"`
	TestName      string `json:"test_name"`
}

// Policy is the owner-controlled trusted verification policy.
type Policy struct {
	Version                  int                 `json:"version"`
	CriteriaVersion          int                 `json:"criteria_version"`
	Checks                   []Check             `json:"checks"`
	ProtectedPaths           []string            `json:"protected_paths"`
	RunOnlyProtectedPaths    []string            `json:"run_only_protected_paths,omitempty"`
	ProtectedTestsHash       string              `json:"protected_tests_hash"`
	RuntimeIdentity          string              `json:"runtime_identity"`
	DependencyIdentity       string              `json:"dependency_identity"`
	FunctionalBindingVersion int                 `json:"functional_binding_version,omitempty"`
	FunctionalBindings       []FunctionalBinding `json:"functional_bindings,omitempty"`
}

// PolicyVersion is the stored policy together with its canonical hash.
type PolicyVersion struct {
	Policy Policy
	Hash   string
}

// FunctionalEvidence is the verifier's record that a bound named behavioral
// test was actually executed by the check and its observed outcome.
type FunctionalEvidence struct {
	RequirementID string `json:"requirement_id"`
	TestFile      string `json:"test_file"`
	TestName      string `json:"test_name"`
	Observed      bool   `json:"observed"`
	Passed        bool   `json:"passed"`
}

// CheckResult is the trusted controller's observation of one check.
type CheckResult struct {
	ID                 string               `json:"id"`
	CommandHash        string               `json:"command_hash"`
	ExitCode           int                  `json:"exit_code"`
	Passed             bool                 `json:"passed"`
	TimedOut           bool                 `json:"timed_out"`
	OutputCapped       bool                 `json:"output_capped"`
	OutputHash         string               `json:"output_hash"`
	OutputExcerpt      string               `json:"output_excerpt,omitempty"`
	DurationMS         int64                `json:"duration_ms"`
	FunctionalEvidence []FunctionalEvidence `json:"functional_evidence,omitempty"`
}

// Manifest binds a verification result to the candidate and every material
// input. Evidence validity (hash integrity) and applicability (identity of
// the inputs now) are separate properties.
type Manifest struct {
	SchemaVersion      int           `json:"schema_version"`
	ID                 string        `json:"id"`
	AdmissionID        string        `json:"admission_id"`
	Scope              string        `json:"scope"`
	RunID              string        `json:"run_id"`
	Workspace          string        `json:"workspace"`
	TaskID             string        `json:"task_id"`
	AttemptID          string        `json:"attempt_id"`
	CandidateRef       string        `json:"candidate_ref"`
	CandidateCommit    string        `json:"candidate_commit"`
	BaselineCommit     string        `json:"baseline_commit"`
	CriteriaVersion    int           `json:"criteria_version"`
	CriteriaHash       string        `json:"criteria_hash"`
	PolicyVersion      int           `json:"policy_version"`
	PolicyHash         string        `json:"policy_hash"`
	ProtectedTestsHash string        `json:"protected_tests_hash"`
	RuntimeIdentity    string        `json:"runtime_identity"`
	DependencyIdentity string        `json:"dependency_identity"`
	ChangedFiles       []string      `json:"changed_files"`
	Results            []CheckResult `json:"results"`
	Status             string        `json:"status"`
	EvidenceHash       string        `json:"evidence_hash"`
	ManifestHash       string        `json:"manifest_hash"`
	CreatedAt          string        `json:"created_at"`
}

// Expectation is what the verifier knows about the material inputs now.
// Empty fields are not re-derived and are therefore not compared; callers
// that can establish them must set them.
type Expectation struct {
	CandidateCommit    string
	CriteriaHash       string
	PolicyHash         string
	ProtectedTestsHash string
	RuntimeIdentity    string
	DependencyIdentity string
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func normalizeCriteria(c Criteria) Criteria {
	out := c
	out.Requirements = append([]Criterion(nil), c.Requirements...)
	sort.Slice(out.Requirements, func(i, j int) bool { return out.Requirements[i].ID < out.Requirements[j].ID })
	return out
}

// ValidateCriteria rejects empty, duplicate, non-mandatory-only criteria.
func ValidateCriteria(c Criteria) error {
	if len(c.Requirements) == 0 {
		return fmt.Errorf("verification: criteria must not be empty")
	}
	seen := map[string]bool{}
	mandatory := false
	for _, r := range c.Requirements {
		if strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.Text) == "" {
			return fmt.Errorf("verification: criterion id and text are required")
		}
		if seen[r.ID] {
			return fmt.Errorf("verification: duplicate criterion %q", r.ID)
		}
		seen[r.ID] = true
		if r.Mandatory {
			mandatory = true
		}
	}
	if !mandatory {
		return fmt.Errorf("verification: at least one criterion must be mandatory")
	}
	return nil
}

// CriteriaHash is the canonical hash of the criteria content and version.
func CriteriaHash(c Criteria) string {
	n := normalizeCriteria(c)
	data, _ := json.Marshal(n)
	return sha256Hex(data)
}

func normalizePolicy(p Policy) Policy {
	out := p
	out.Checks = append([]Check(nil), p.Checks...)
	sort.Slice(out.Checks, func(i, j int) bool { return out.Checks[i].ID < out.Checks[j].ID })
	for i := range out.Checks {
		out.Checks[i].Command = append([]string(nil), out.Checks[i].Command...)
		out.Checks[i].Covers = append([]string(nil), out.Checks[i].Covers...)
		sort.Strings(out.Checks[i].Covers)
	}
	out.ProtectedPaths = append([]string(nil), p.ProtectedPaths...)
	sort.Strings(out.ProtectedPaths)
	out.RunOnlyProtectedPaths = append([]string(nil), p.RunOnlyProtectedPaths...)
	sort.Strings(out.RunOnlyProtectedPaths)
	out.FunctionalBindings = append([]FunctionalBinding(nil), p.FunctionalBindings...)
	sort.Slice(out.FunctionalBindings, func(i, j int) bool {
		a, b := out.FunctionalBindings[i], out.FunctionalBindings[j]
		if a.RequirementID != b.RequirementID {
			return a.RequirementID < b.RequirementID
		}
		if a.CheckID != b.CheckID {
			return a.CheckID < b.CheckID
		}
		if a.TestFile != b.TestFile {
			return a.TestFile < b.TestFile
		}
		return a.TestName < b.TestName
	})
	return out
}

var shellCommands = map[string]bool{
	"sh": true, "bash": true, "zsh": true, "dash": true, "fish": true,
	"cmd": true, "cmd.exe": true, "powershell": true, "pwsh": true,
}

// SafeRelativePath reports whether p is a clean, relative path that cannot
// escape a disposable root.
func SafeRelativePath(p string) bool {
	if p == "" || strings.ContainsAny(p, "\x00\r\n\\") || strings.HasPrefix(p, "/") {
		return false
	}
	clean := path.Clean(p)
	return clean != "." && clean != ".." && !strings.HasPrefix(clean, "../") && clean == p
}

// ValidatePolicy rejects unsafe or unbounded trusted checks.
func ValidatePolicy(p Policy, criteria *Criteria) error {
	if len(p.Checks) == 0 {
		return fmt.Errorf("verification: policy must declare at least one check")
	}
	if len(p.Checks) > 32 {
		return fmt.Errorf("verification: too many checks")
	}
	criteriaIDs := map[string]bool{}
	if criteria != nil {
		for _, r := range criteria.Requirements {
			criteriaIDs[r.ID] = true
		}
	}
	seen := map[string]bool{}
	for _, c := range p.Checks {
		if strings.TrimSpace(c.ID) == "" || seen[c.ID] {
			return fmt.Errorf("verification: check id missing or duplicated")
		}
		seen[c.ID] = true
		if len(c.Command) == 0 || len(c.Command) > 32 {
			return fmt.Errorf("verification: check %q has an invalid command", c.ID)
		}
		if shellCommands[strings.ToLower(path.Base(c.Command[0]))] {
			return fmt.Errorf("verification: check %q must not invoke a shell", c.ID)
		}
		for _, arg := range c.Command {
			if arg == "" || strings.ContainsAny(arg, "\x00\r\n") {
				return fmt.Errorf("verification: check %q has an invalid argument", c.ID)
			}
		}
		if c.TimeoutSeconds < 0 || c.TimeoutSeconds > 3600 {
			return fmt.Errorf("verification: check %q timeout out of range", c.ID)
		}
		if c.MaxOutputBytes < 0 || c.MaxOutputBytes > 1<<20 {
			return fmt.Errorf("verification: check %q output cap out of range", c.ID)
		}
		if c.Scope != "" && c.Scope != ScopeTask && c.Scope != ScopeRun {
			return fmt.Errorf("verification: check %q has invalid scope", c.ID)
		}
		for _, id := range c.Covers {
			if criteria != nil && !criteriaIDs[id] {
				return fmt.Errorf("verification: check %q covers unknown criterion %q", c.ID, id)
			}
		}
	}
	if !hex64(p.ProtectedTestsHash) || strings.TrimSpace(p.RuntimeIdentity) == "" || strings.TrimSpace(p.DependencyIdentity) == "" {
		return fmt.Errorf("verification: policy must bind protected-test, runtime and dependency identities")
	}
	protectedSet := map[string]bool{}
	for _, path := range p.ProtectedPaths {
		if !SafeRelativePath(path) {
			return fmt.Errorf("verification: unsafe protected path %q", path)
		}
		protectedSet[path] = true
	}
	runOnlySet := map[string]bool{}
	for _, path := range p.RunOnlyProtectedPaths {
		if !SafeRelativePath(path) || !protectedSet[path] {
			return fmt.Errorf("verification: run-only protected path %q must be a protected path", path)
		}
		runOnlySet[path] = true
	}
	checksByID := map[string]Check{}
	for _, c := range p.Checks {
		checksByID[c.ID] = c
	}
	if p.FunctionalBindingVersion != 0 || len(p.FunctionalBindings) > 0 {
		if p.FunctionalBindingVersion != FunctionalBindingVersion {
			return fmt.Errorf("verification: unsupported functional binding version %d", p.FunctionalBindingVersion)
		}
		if len(p.FunctionalBindings) == 0 {
			return fmt.Errorf("verification: functional binding version requires explicit bindings")
		}
		boundRequirements := map[string]bool{}
		seenBinding := map[FunctionalBinding]bool{}
		for _, b := range p.FunctionalBindings {
			if strings.TrimSpace(b.RequirementID) == "" || strings.TrimSpace(b.CheckID) == "" || strings.TrimSpace(b.TestName) == "" {
				return fmt.Errorf("verification: functional binding requires requirement, check and test")
			}
			if boundRequirements[b.RequirementID] {
				return fmt.Errorf("verification: duplicate functional binding for requirement %q", b.RequirementID)
			}
			boundRequirements[b.RequirementID] = true
			if seenBinding[b] {
				return fmt.Errorf("verification: duplicate functional binding")
			}
			seenBinding[b] = true
			check, ok := checksByID[b.CheckID]
			if !ok {
				return fmt.Errorf("verification: functional binding cites unknown check %q", b.CheckID)
			}
			if !check.Mandatory {
				return fmt.Errorf("verification: functional binding check %q must be mandatory", b.CheckID)
			}
			if check.Scope != ScopeTask && check.Scope != ScopeRun {
				return fmt.Errorf("verification: functional binding check %q must declare task or run scope", b.CheckID)
			}
			if !SafeRelativePath(b.TestFile) || !strings.HasSuffix(b.TestFile, "_test.go") || !protectedSet[b.TestFile] || (check.Scope == ScopeTask && runOnlySet[b.TestFile]) {
				return fmt.Errorf("verification: functional binding test file %q must be a protected Go test", b.TestFile)
			}
			if !validGoTestName(b.TestName) {
				return fmt.Errorf("verification: invalid functional test name %q", b.TestName)
			}
		}
	}
	if criteria != nil {
		covered := map[string]bool{}
		for _, c := range p.Checks {
			for _, id := range c.Covers {
				covered[id] = covered[id] || c.Mandatory
			}
		}
		for _, r := range criteria.Requirements {
			if r.Mandatory && !covered[r.ID] {
				return fmt.Errorf("verification: mandatory criterion %q has no covering check", r.ID)
			}
		}
	}
	return nil
}

func validGoTestName(name string) bool {
	if !strings.HasPrefix(name, "Test") || len(name) == 4 {
		return false
	}
	for i, r := range name {
		if i == 0 {
			continue
		}
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
		default:
			return false
		}
	}
	c := name[4]
	return c < 'a' || c > 'z'
}

// FunctionalBindingFor returns the explicit binding for a requirement, if any.
func FunctionalBindingFor(p Policy, requirementID string) (FunctionalBinding, bool) {
	for _, b := range p.FunctionalBindings {
		if b.RequirementID == requirementID {
			return b, true
		}
	}
	return FunctionalBinding{}, false
}

// FunctionalBindingsForCheck returns every binding authorized by one check.
func FunctionalBindingsForCheck(p Policy, checkID string) []FunctionalBinding {
	var out []FunctionalBinding
	for _, b := range p.FunctionalBindings {
		if b.CheckID == checkID {
			out = append(out, b)
		}
	}
	return out
}

// PolicyHash is the canonical hash of the policy content and version.
func PolicyHash(p Policy) string {
	n := normalizePolicy(p)
	data, _ := json.Marshal(n)
	return sha256Hex(data)
}

// WithHashes computes the evidence and manifest hashes. It is deterministic:
// results and changed files are sorted first.
func (m Manifest) WithHashes() (Manifest, error) {
	m.SchemaVersion = SchemaVersion
	m.ChangedFiles = append([]string(nil), m.ChangedFiles...)
	sort.Strings(m.ChangedFiles)
	m.Results = append([]CheckResult(nil), m.Results...)
	sort.Slice(m.Results, func(i, j int) bool { return m.Results[i].ID < m.Results[j].ID })
	evidence, err := json.Marshal(m.Results)
	if err != nil {
		return m, fmt.Errorf("verification: marshal results: %w", err)
	}
	m.EvidenceHash = sha256Hex(evidence)
	m.ManifestHash = ""
	body, err := json.Marshal(m)
	if err != nil {
		return m, fmt.Errorf("verification: marshal manifest: %w", err)
	}
	m.ManifestHash = sha256Hex(body)
	return m, nil
}

// ValidateManifest recomputes both hashes and rejects tampered evidence.
func ValidateManifest(m Manifest) error {
	if m.SchemaVersion != SchemaVersion {
		return fmt.Errorf("%w: schema version %d", ErrCorrupt, m.SchemaVersion)
	}
	want, err := m.WithHashes()
	if err != nil {
		return err
	}
	if want.EvidenceHash != m.EvidenceHash || want.ManifestHash != m.ManifestHash {
		return fmt.Errorf("%w: hash mismatch", ErrCorrupt)
	}
	return nil
}

// Applicability compares the manifest identities with the expectation. Empty
// expectation fields are explicitly not re-derived and are skipped.
func (m Manifest) Applicability(e Expectation) (bool, string) {
	switch {
	case e.CandidateCommit != "" && e.CandidateCommit != m.CandidateCommit:
		return false, "candidate_changed"
	case e.CriteriaHash != "" && e.CriteriaHash != m.CriteriaHash:
		return false, "criteria_changed"
	case e.PolicyHash != "" && e.PolicyHash != m.PolicyHash:
		return false, "policy_changed"
	case e.ProtectedTestsHash != "" && e.ProtectedTestsHash != m.ProtectedTestsHash:
		return false, "protected_tests_changed"
	case e.RuntimeIdentity != "" && e.RuntimeIdentity != m.RuntimeIdentity:
		return false, "runtime_changed"
	case e.DependencyIdentity != "" && e.DependencyIdentity != m.DependencyIdentity:
		return false, "dependency_changed"
	}
	return true, ""
}

// FreshAfter reports whether the manifest was created strictly after ts.
func (m Manifest) FreshAfter(ts string) bool {
	if ts == "" {
		return false
	}
	created, err1 := time.Parse(time.RFC3339Nano, m.CreatedAt)
	after, err2 := time.Parse(time.RFC3339Nano, ts)
	if err1 == nil && err2 == nil {
		return created.After(after)
	}
	return m.CreatedAt > ts
}

// CommandHash is the canonical hash of one policy command, used by callers
// that build manifests in tests or fixtures.
func CommandHash(cmd []string) string { return commandHash(cmd) }

// ChecksForScope returns the checks applicable to a manifest scope. Checks with
// an empty scope apply to both legacy task and run verification.
func ChecksForScope(p Policy, scope string) []Check {
	out := make([]Check, 0, len(p.Checks))
	for _, c := range p.Checks {
		if c.Scope == "" || c.Scope == scope {
			out = append(out, c)
		}
	}
	return out
}
