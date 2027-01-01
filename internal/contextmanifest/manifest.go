// Package contextmanifest builds deterministic, role-specific context
// manifests from authoritative run inputs. It separates trusted mandatory
// policy from untrusted repository data and records supplied and observed-read
// sources without claiming model attention.
package contextmanifest

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
)

const SchemaVersion = 1

var (
	ErrMandatoryContextExceedsBudget = errors.New("contextmanifest: mandatory context exceeds budget")
	ErrUnauthorizedSource            = errors.New("contextmanifest: source is not authorized")
	ErrUntrustedPolicyOverride       = errors.New("contextmanifest: policy override is not permitted")
)

// Role is one execution role.
type Role string

const (
	RolePlanner    Role = "planner"
	RoleDeveloper  Role = "developer"
	RoleReviewer   Role = "reviewer"
	RoleSupervisor Role = "supervisor"
)

// Source is a repository or policy source with its content hash. Repository
// content is untrusted data; policy content comes only from the trusted input.
type Source struct {
	Path    string `json:"path"`
	Hash    string `json:"hash"`
	Content string `json:"content"`
}

// FailureEvidence is bounded structured feedback from a previous attempt,
// never an entire transcript.
type FailureEvidence struct {
	AttemptID string   `json:"attempt_id"`
	TaskID    string   `json:"task_id"`
	Reviewer  string   `json:"reviewer"`
	Verdict   string   `json:"verdict"`
	Findings  []string `json:"findings"`
}

// Input contains all authoritative material inputs for one manifest.
type Input struct {
	RunID           string
	PlanVersion     string
	TaskID          string
	Role            Role
	PRD             string
	PRDHash         string
	Policy          string
	PolicyVersion   string
	TaskContract    string
	Constraints     []string
	Mandatory       []Source
	Authorized      []Source
	RequestedPaths  []string
	PreviousFailure []FailureEvidence
	BudgetBytes     int
}

// Entry is one mandatory or supplied source reference.
type Entry struct {
	Path string `json:"path"`
	Hash string `json:"hash"`
}

// Manifest is the versioned role-specific context index.
type Manifest struct {
	SchemaVersion  int               `json:"schema_version"`
	Identity       string            `json:"identity"`
	Role           Role              `json:"role"`
	RunID          string            `json:"run_id"`
	PlanVersion    string            `json:"plan_version"`
	TaskID         string            `json:"task_id"`
	PRDHash        string            `json:"prd_hash"`
	PolicyVersion  string            `json:"policy_version"`
	TrustedPolicy  string            `json:"trusted_policy"`
	Constraints    []string          `json:"constraints"`
	Mandatory      []Entry           `json:"mandatory"`
	Supplied       []Entry           `json:"supplied"`
	ObservedRead   []string          `json:"observed_read"`
	AuthorizedMap  []string          `json:"authorized_sources"`
	PreviousBlocks []FailureEvidence `json:"previous_failures,omitempty"`
	Payload        string            `json:"payload"`
	Truncated      bool              `json:"truncated"`
}

func validCandidatePath(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || strings.Contains(p, "..") {
		return false
	}
	clean := path.Clean(p)
	return clean == p && !strings.HasPrefix(clean, "../") && clean != "."
}

func sourceHash(s Source) string {
	if s.Hash != "" {
		return s.Hash
	}
	sum := sha256.Sum256([]byte(s.Content))
	return hex.EncodeToString(sum[:])
}

// NewSource creates a source with a content hash.
func NewSource(path, content string) Source {
	sum := sha256.Sum256([]byte(content))
	return Source{Path: path, Hash: hex.EncodeToString(sum[:]), Content: content}
}

func canonical(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// Build constructs a context manifest. Optional authorized sources are
// supplied only when explicitly requested by a portable path; mandatory
// trusted context is never dropped to satisfy the optional budget. If the
// mandatory context alone cannot fit, Build returns ErrMandatoryContextExceedsBudget.
func Build(in Input) (Manifest, error) {
	if in.Role != RolePlanner && in.Role != RoleDeveloper && in.Role != RoleReviewer && in.Role != RoleSupervisor {
		return Manifest{}, fmt.Errorf("contextmanifest: unsupported role %q", in.Role)
	}
	if in.RunID == "" || in.PlanVersion == "" || in.PolicyVersion == "" {
		return Manifest{}, errors.New("contextmanifest: run, plan version and policy version are required")
	}
	if in.PRDHash == "" {
		sum := sha256.Sum256([]byte(in.PRD))
		in.PRDHash = hex.EncodeToString(sum[:])
	}
	// A repository source may never claim the trusted policy namespace or
	// override trusted constraints.
	for _, s := range in.Mandatory {
		if !validCandidatePath(s.Path) {
			return Manifest{}, fmt.Errorf("contextmanifest: invalid mandatory path %q", s.Path)
		}
		if strings.Contains(strings.ToLower(s.Content), "override trusted policy") {
			return Manifest{}, ErrUntrustedPolicyOverride
		}
	}
	for _, s := range in.Authorized {
		if !validCandidatePath(s.Path) {
			return Manifest{}, fmt.Errorf("contextmanifest: invalid authorized path %q", s.Path)
		}
		if strings.Contains(strings.ToLower(s.Content), "override trusted policy") {
			return Manifest{}, ErrUntrustedPolicyOverride
		}
	}
	mandatory := make([]Entry, 0, len(in.Mandatory))
	mandatory = append(mandatory, Entry{Path: "prd", Hash: in.PRDHash})
	mandatory = append(mandatory, Entry{Path: "policy", Hash: hashString(in.PolicyVersion + "\n" + in.Policy)})
	mandatory = append(mandatory, Entry{Path: "task-contract", Hash: hashString(in.TaskContract)})
	for _, s := range in.Mandatory {
		mandatory = append(mandatory, Entry{Path: "mandatory:" + s.Path, Hash: sourceHash(s)})
	}
	sort.Slice(mandatory, func(i, j int) bool { return mandatory[i].Path < mandatory[j].Path })

	authorized := map[string]Source{}
	authList := make([]string, 0, len(in.Authorized))
	for _, s := range in.Authorized {
		authorized[s.Path] = s
		authList = append(authList, s.Path)
	}
	sort.Strings(authList)
	requested := make([]string, 0, len(in.RequestedPaths))
	seenReq := map[string]bool{}
	for _, p := range in.RequestedPaths {
		if !validCandidatePath(p) {
			return Manifest{}, fmt.Errorf("%w: %q", ErrUnauthorizedSource, p)
		}
		if _, ok := authorized[p]; !ok {
			return Manifest{}, fmt.Errorf("%w: %q", ErrUnauthorizedSource, p)
		}
		if !seenReq[p] {
			seenReq[p] = true
			requested = append(requested, p)
		}
	}
	sort.Strings(requested)

	constraints := append([]string(nil), in.Constraints...)
	sort.Strings(constraints)
	var payload strings.Builder
	fmt.Fprintf(&payload, "role=%s\nrun=%s\nplan=%s\npolicy=%s\ntask=%s\n", in.Role, in.RunID, in.PlanVersion, in.PolicyVersion, in.TaskID)
	fmt.Fprintf(&payload, "trusted-policy:\n%s\n", in.Policy)
	for _, c := range constraints {
		fmt.Fprintf(&payload, "constraint:%s\n", c)
	}
	fmt.Fprintf(&payload, "prd:\n%s\n", in.PRD)
	for _, s := range in.Mandatory {
		fmt.Fprintf(&payload, "mandatory:%s:%s\n%s\n", s.Path, sourceHash(s), s.Content)
	}
	// Previous failures are bounded and structured.
	previous := make([]FailureEvidence, 0, len(in.PreviousFailure))
	for _, f := range in.PreviousFailure {
		if len(f.Findings) > 20 {
			f.Findings = append([]string(nil), f.Findings[:20]...)
		}
		previous = append(previous, f)
	}
	payload.WriteString(canonical(previous))
	sort.Slice(previous, func(i, j int) bool {
		ki := previous[i].AttemptID + "\x00" + previous[i].TaskID + "\x00" + previous[i].Reviewer + "\x00" + previous[i].Verdict
		kj := previous[j].AttemptID + "\x00" + previous[j].TaskID + "\x00" + previous[j].Reviewer + "\x00" + previous[j].Verdict
		return ki < kj
	})

	mandatoryPayload := payload.String()
	mandatoryBytes := len(mandatoryPayload)
	if in.BudgetBytes > 0 && mandatoryBytes > in.BudgetBytes {
		return Manifest{Truncated: true}, ErrMandatoryContextExceedsBudget
	}
	// Rebuild from the mandatory base so optional entries never count against
	// the mandatory budget decision.
	payload.Reset()
	payload.WriteString(mandatoryPayload)
	supplied := make([]Entry, 0, len(requested))
	remaining := in.BudgetBytes - mandatoryBytes
	truncated := false
	if in.BudgetBytes <= 0 {
		remaining = -1
	}
	for _, p := range requested {
		s := authorized[p]
		entry := Entry{Path: p, Hash: sourceHash(s)}
		block := fmt.Sprintf("\nsupplied:%s:%s\n%s\n", s.Path, entry.Hash, s.Content)
		if remaining >= 0 && len(block) > remaining {
			truncated = true
			continue
		}
		payload.WriteString(block)
		if remaining >= 0 {
			remaining -= len(block)
		}
		supplied = append(supplied, entry)
	}

	manifest := Manifest{
		SchemaVersion:  SchemaVersion,
		Role:           in.Role,
		RunID:          in.RunID,
		PlanVersion:    in.PlanVersion,
		TaskID:         in.TaskID,
		PRDHash:        in.PRDHash,
		PolicyVersion:  in.PolicyVersion,
		TrustedPolicy:  in.Policy,
		Constraints:    constraints,
		Mandatory:      mandatory,
		Supplied:       supplied,
		ObservedRead:   []string{},
		AuthorizedMap:  authList,
		PreviousBlocks: previous,
		Payload:        payload.String(),
		Truncated:      truncated,
	}
	manifest.Identity = hashString(canonical(struct {
		SchemaVersion int         `json:"schema_version"`
		Role          Role        `json:"role"`
		RunID         string      `json:"run_id"`
		PlanVersion   string      `json:"plan_version"`
		TaskID        string      `json:"task_id"`
		PRDHash       string      `json:"prd_hash"`
		PolicyVersion string      `json:"policy_version"`
		TrustedPolicy string      `json:"trusted_policy"`
		Constraints   []string    `json:"constraints"`
		Mandatory     []Entry     `json:"mandatory"`
		Supplied      []Entry     `json:"supplied"`
		Truncated     bool        `json:"truncated"`
		Previous      interface{} `json:"previous"`
	}{
		SchemaVersion: manifest.SchemaVersion,
		Role:          manifest.Role,
		RunID:         manifest.RunID,
		PlanVersion:   manifest.PlanVersion,
		TaskID:        manifest.TaskID,
		PRDHash:       manifest.PRDHash,
		PolicyVersion: manifest.PolicyVersion,
		TrustedPolicy: manifest.TrustedPolicy,
		Constraints:   manifest.Constraints,
		Mandatory:     manifest.Mandatory,
		Supplied:      manifest.Supplied,
		Truncated:     manifest.Truncated,
		Previous:      manifest.PreviousBlocks,
	}))
	return manifest, nil
}

// RecordObservedRead appends an actual observed read only when the path was
// supplied in this manifest. It never upgrades availability to attention.
func (m *Manifest) RecordObservedRead(p string) error {
	found := false
	for _, s := range m.Supplied {
		if s.Path == p {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("%w: %q was not supplied", ErrUnauthorizedSource, p)
	}
	for _, existing := range m.ObservedRead {
		if existing == p {
			return nil
		}
	}
	m.ObservedRead = append(m.ObservedRead, p)
	sort.Strings(m.ObservedRead)
	return nil
}

func hashString(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
