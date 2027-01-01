package campaign

import (
	"context"
	"errors"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

var (
	ErrCampaignNotFound           = errors.New("campaign: not found")
	ErrCampaignExists             = errors.New("campaign: already exists")
	ErrCampaignClosed             = errors.New("campaign: closed")
	ErrCampaignDeadline           = errors.New("campaign: deadline reached")
	ErrRunNotFound                = errors.New("campaign: run not found")
	ErrRunAlreadyStarted          = errors.New("campaign: run already started")
	ErrRunOutOfOrder              = errors.New("campaign: run out of order")
	ErrRunNotRunning              = errors.New("campaign: run not running")
	ErrCallReserved               = errors.New("campaign: call already reserved")
	ErrCallNotFound               = errors.New("campaign: call not found")
	ErrCallObserved               = errors.New("campaign: call already observed")
	ErrCallNotExpected            = errors.New("campaign: call is not expected")
	ErrCallNotUnknown             = errors.New("campaign: call is not unknown")
	ErrCallReconciliationRequired = errors.New("campaign: unknown call requires authoritative reconciliation evidence")
	ErrReconciliationEvidence     = errors.New("campaign: reconciliation evidence invalid or already used")
	ErrReconciliationUnavailable  = errors.New("campaign: authoritative reconciliation unavailable")
	ErrReconciliationRejected     = errors.New("campaign: authoritative reconciliation rejected")
	ErrIntentNotFound             = errors.New("campaign: execution intent not found")
	ErrCallPending                = errors.New("campaign: call accounting incomplete")
	ErrBudgetExhausted            = gateway.ErrCampaignBudgetExhausted
	ErrCostUnknown                = errors.New("campaign: unknown cost blocks admission")
	ErrExecutionNotFound          = errors.New("campaign: execution domain not found")
	ErrExecutionExists            = errors.New("campaign: execution domain already exists")
	ErrReplicaNotAllowed          = errors.New("campaign: replica not admissible under bounded replacement")
	ErrReplicaLimit               = errors.New("campaign: bounded replica limit reached")
	ErrDomainQuarantined          = errors.New("campaign: domain quarantine blocks admission")
	ErrQuotaBlocked               = errors.New("campaign: provider quota evidence blocks admission")
	ErrInvalid                    = errors.New("campaign: invalid input")
)

type RunStatus string

const (
	RunPending         RunStatus = "pending"
	RunRunning         RunStatus = "running"
	RunCompleted       RunStatus = "completed"
	RunFailed          RunStatus = "failed"
	RunAborted         RunStatus = "aborted"
	RunTimedOut        RunStatus = "timed_out"
	RunBudgetExhausted RunStatus = "budget_exhausted"
	RunCampaignTimeout RunStatus = "campaign_timeout"
	RunInconclusive    RunStatus = "inconclusive"
)

type CallState string

const (
	CallExpected CallState = "expected"
	CallObserved CallState = "observed"
	CallUnknown  CallState = "unknown"
)

type Provenance string

const (
	ProvenanceMeasured  Provenance = "measured"
	ProvenanceEstimated Provenance = "estimated"
	ProvenanceUnknown   Provenance = "unknown"
)

type ExecutionKind string

const (
	ExecutionOriginal ExecutionKind = "original"
	ExecutionReplica  ExecutionKind = "replica"
)

type Execution struct {
	CampaignID          string
	ExecutionID         string
	LogicalSlot         int
	RunID               string
	Kind                ExecutionKind
	OriginalExecutionID string
	Root                string
	FixtureIdentity     string
	CandidateDigest     string
	ConfigDigest        string
	Project             string
	Repetition          int
	Status              string
	InvalidEvidence     string
	CreatedAt           string
}

// ReconciliationOriginal is the canonical original request identity passed to
// the authoritative verifier. It is derived from persisted ledger state, never
// from caller claims.
type ReconciliationOriginal struct {
	CampaignID         string
	RunID              string
	ExecutionID        string
	CallID             string
	Model              string
	ReservedUSD        float64
	CreatedAt          string
	RequestFingerprint string
}

// ReconciliationClaim is the callback's request to settle an unknown call.
// Proof carries the provider/authority evidence reference; the verifier must
// authenticate it and return a matching VerifiedReconciliation.
type ReconciliationClaim struct {
	CampaignID         string
	RunID              string
	ExecutionID        string
	CallID             string
	Provider           string
	RequestFingerprint string
	EvidenceDigest     string
	Authority          string
	Proof              string
	Usage              Usage
	IssuedAt           time.Time
}

// VerifiedReconciliation is what an authoritative verifier returns after
// validating the provider evidence. It must match the original call and claim.
type VerifiedReconciliation struct {
	CampaignID         string
	RunID              string
	ExecutionID        string
	CallID             string
	Provider           string
	RequestFingerprint string
	EvidenceDigest     string
	Authority          string
	Usage              Usage
	IssuedAt           time.Time
}

// ReconciliationVerifier verifies provider-side authoritative evidence (for
// example a signed billing receipt). Production has no provider reconciliation
// API, so no verifier is installed and reconciliation remains unavailable.
type ReconciliationVerifier interface {
	VerifyReconciliation(ctx context.Context, original ReconciliationOriginal, claim ReconciliationClaim) (VerifiedReconciliation, error)
}

// ReplicaProof is the deterministic evidence required before an
// infrastructure-invalid original may be replaced. Every condition is
// mandatory; missing proof refuses the replica.
type ReplicaProof struct {
	NoProviderRequestSent bool
	NoUncertainEffects    bool
	NoProductiveWork      bool
	NoUnknownCost         bool
	ReservationReleased   bool
	EvidenceDigest        string
}

type Config struct {
	ID                   string
	ProtocolSHA256       string
	GlobalCapUSD         float64
	PerRunCapUSD         float64
	Deadline             time.Time
	Slots                []Slot
	MinFreeBytes         uint64
	RequireProviderQuota bool
	QuotaTTL             time.Duration
	QuotaMinFreePercent  int
}

type Slot struct {
	Slot       int
	Block      string
	Project    string
	Repetition int
	Position   int
	Arm        string
}

type Usage struct {
	CostUSD       *float64
	AllowanceUSD  float64
	BillingSource string
	InputTokens   int64
	OutputTokens  int64
	Provenance    Provenance
}

type Call struct {
	RunID         string
	CallID        string
	Arm           string
	Model         string
	State         CallState
	ReservedUSD   float64
	CostUSD       *float64
	Provenance    Provenance
	InputTokens   int64
	OutputTokens  int64
	AllowanceUSD  float64
	BillingSource string
	CreatedAt     string
	UpdatedAt     string
}

type UsageSummary struct {
	Calls        int
	Expected     int
	Observed     int
	Unknown      int
	CostUSD      float64
	ReservedUSD  float64
	AllowanceUSD float64
	InputTokens  int64
	OutputTokens int64
	Provenance   Provenance
	estimated    bool
}

type RunSummary struct {
	Slot       int
	Block      string
	Project    string
	Repetition int
	Position   int
	Arm        string
	RunID      string
	Status     RunStatus
	StartedAt  string
	StoppedAt  string
	Usage      UsageSummary
}

type ArmSummary struct {
	Arm   string
	Usage UsageSummary
}

type Snapshot struct {
	CampaignID     string
	ProtocolSHA256 string
	Status         string
	GlobalCapUSD   float64
	PerRunCapUSD   float64
	Deadline       time.Time
	Usage          UsageSummary
	Runs           []RunSummary
	Arms           []ArmSummary
	Calls          []Call
}

var safeID = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)
var hexDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)

func ValidID(s string) bool {
	return safeID.MatchString(s)
}

func validID(s string) bool {
	return ValidID(s)
}

func validDigest(s string) bool {
	return hexDigest.MatchString(s)
}

func finitePositive(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0
}

func finiteNonNegative(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

func validArm(s string) bool {
	return s == "A" || s == "B" || s == "C"
}

func validSlot(s Slot) bool {
	return s.Slot >= 1 && strings.TrimSpace(s.Block) == s.Block && s.Block != "" &&
		strings.TrimSpace(s.Project) == s.Project && s.Project != "" &&
		s.Repetition >= 1 && s.Position >= 1 && validArm(s.Arm)
}

func validateSlots(slots []Slot) error {
	if len(slots) == 0 {
		return ErrInvalid
	}
	for i, slot := range slots {
		if !validSlot(slot) || slot.Slot != i+1 {
			return ErrInvalid
		}
	}
	return nil
}

func validateConfig(cfg Config) error {
	if !validID(cfg.ID) || !validDigest(cfg.ProtocolSHA256) || !finitePositive(cfg.GlobalCapUSD) ||
		!finitePositive(cfg.PerRunCapUSD) || cfg.PerRunCapUSD > cfg.GlobalCapUSD ||
		cfg.Deadline.IsZero() || validateSlots(cfg.Slots) != nil {
		return ErrInvalid
	}
	if cfg.RequireProviderQuota && (cfg.QuotaTTL <= 0 || cfg.QuotaMinFreePercent < 0 || cfg.QuotaMinFreePercent > 100) {
		return ErrInvalid
	}
	return nil
}

func terminalStatus(status RunStatus) bool {
	switch status {
	case RunCompleted, RunFailed, RunAborted, RunTimedOut, RunBudgetExhausted, RunCampaignTimeout, RunInconclusive:
		return true
	default:
		return false
	}
}

func validProvenance(p Provenance) bool {
	return p == ProvenanceMeasured || p == ProvenanceEstimated || p == ProvenanceUnknown
}

func normalizeUsage(u Usage) (CallState, *float64, Provenance, error) {
	if !finiteNonNegative(u.AllowanceUSD) || u.InputTokens < 0 || u.OutputTokens < 0 {
		return "", nil, "", ErrInvalid
	}
	if u.CostUSD == nil {
		if u.Provenance != "" && u.Provenance != ProvenanceUnknown {
			return "", nil, "", ErrInvalid
		}
		return CallUnknown, nil, ProvenanceUnknown, nil
	}
	if !finiteNonNegative(*u.CostUSD) {
		return "", nil, "", ErrInvalid
	}
	p := u.Provenance
	if p == "" {
		p = ProvenanceMeasured
	}
	if !validProvenance(p) || p == ProvenanceUnknown {
		return "", nil, "", ErrInvalid
	}
	cost := *u.CostUSD
	return CallObserved, &cost, p, nil
}

func exceeds(total, bound, cap float64) bool {
	return total+bound > cap+1e-9
}
