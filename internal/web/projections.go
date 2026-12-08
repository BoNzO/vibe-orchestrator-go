package web

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// Provenance classes separate an agent's claim from a runtime observation, an
// owner decision and a controller transition. The UI must never present an
// agent claim as evidence or approval.
const (
	ProvenanceAgentClaim           = "agent_claim"
	ProvenanceRuntimeObserved      = "runtime_observed"
	ProvenanceOwnerDecision        = "owner_decision"
	ProvenanceControllerTransition = "controller_transition"
)

// classifyEvent maps one persisted event to its provenance. It reads only the
// event type and actor, so no schema migration is required.
func classifyEvent(typ, actor string) string {
	if actor == "owner" {
		return ProvenanceOwnerDecision
	}
	switch {
	case strings.HasPrefix(typ, "agent.") || typ == "run.prompt":
		return ProvenanceAgentClaim
	case typ == "run.agent_started" || typ == "run.agent_finished",
		strings.HasPrefix(typ, "execution."),
		strings.HasPrefix(typ, "gateway."):
		return ProvenanceRuntimeObserved
	default:
		return ProvenanceControllerTransition
	}
}

// BoardWriter separates a durable intent from an observed worker. An
// unsettled intent is not, by itself, proof that a worker exists.
type BoardWriter struct {
	Intent   int `json:"intent"`
	Observed int `json:"observed"`
	Max      int `json:"max"`
}

type BoardQuarantine struct {
	RunOpen    int  `json:"run_open"`
	DomainOpen int  `json:"domain_open"`
	Clean      bool `json:"clean"`
}

type BoardBudget struct {
	AttemptsUsed int64   `json:"attempts_used"`
	AttemptsMax  int64   `json:"attempts_max"`
	Percent      int     `json:"percent"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CostUSD      float64 `json:"cost_usd"`
}

type BoardTask struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	Lane       string `json:"lane"`
	Agent      string `json:"agent"`
	AgentModel string `json:"agent_model"`
	Attempts   int    `json:"attempts"`
}

type BoardAgent struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Model     string `json:"model"`
	State     string `json:"state"`
	Authority string `json:"authority"`
}

type BoardEvent struct {
	Type       string `json:"type"`
	Actor      string `json:"actor"`
	Provenance string `json:"provenance"`
	At         string `json:"at"`
}

type Board struct {
	RunID            string          `json:"run_id"`
	Status           string          `json:"status"`
	Project          string          `json:"project"`
	NeedsAttention   bool            `json:"needs_attention"`
	AttentionReasons []string        `json:"attention_reasons"`
	Writer           BoardWriter     `json:"writer"`
	Quarantine       BoardQuarantine `json:"quarantine"`
	Budget           *BoardBudget    `json:"budget"`
	Tasks            []BoardTask     `json:"tasks"`
	Agents           []BoardAgent    `json:"agents"`
	LastEvent        *BoardEvent     `json:"last_event"`
}

var attentionStatuses = map[string]bool{
	"awaiting_human":         true,
	"blocked":                true,
	"awaiting_plan_approval": true,
}

func taskLane(status string) string {
	switch status {
	case "pending", "ready":
		return "Ready"
	case "running":
		return "Running"
	case "verifying":
		return "Verifying"
	case "rework":
		return "Rework"
	case "blocked":
		return "Parked"
	case "approved":
		return "Approved"
	case "skipped":
		return "Skipped"
	default:
		return status
	}
}

// buildBoard assembles the Inspector/navigation projection from the journal
// only. Missing values stay explicitly unavailable; nothing is invented.
func buildBoard(ctx context.Context, db *storage.DB, cfg contracts.Config, workspace, runID string) (Board, error) {
	out := Board{RunID: runID, Tasks: []BoardTask{}, Agents: []BoardAgent{}, AttentionReasons: []string{}, Writer: BoardWriter{Max: 1}}
	if runID == "" {
		return out, storage.ErrNotFound
	}
	run, err := db.GetRun(ctx, db, runID)
	if err != nil {
		return out, err
	}
	out.Status = run.Status

	intents, err := db.ExecutionIntentsForRun(ctx, runID)
	if err != nil {
		return out, err
	}
	intentIDs := make(map[string]bool, len(intents))
	for _, i := range intents {
		intentIDs[i.ID] = true
		if i.Phase != "settled" {
			out.Writer.Intent++
			effects, err := db.ListExecutionEffects(ctx, i.ID)
			if err != nil {
				return out, err
			}
			for _, e := range effects {
				if e.Kind == "runtime" && e.State == "observed" {
					out.Writer.Observed++
					break
				}
			}
		}
		if out.Project == "" && i.Workspace != "" {
			out.Project = filepath.Base(i.Workspace)
		}
	}
	if out.Project == "" && workspace != "" {
		out.Project = filepath.Base(workspace)
	}

	open, err := db.UnresolvedExecutionIncidents(ctx)
	if err != nil {
		return out, err
	}
	for _, inc := range open {
		if intentIDs[inc.IntentID] {
			out.Quarantine.RunOpen++
		}
	}
	if out.Quarantine.DomainOpen, err = db.OpenDomainIncidentCount(ctx); err != nil {
		return out, err
	}
	out.Quarantine.Clean = out.Quarantine.RunOpen == 0 && out.Quarantine.DomainOpen == 0

	tasks, err := db.ListTasks(ctx, db, runID)
	if err != nil {
		return out, err
	}
	developer := cfg.Agents.Developer.Model
	reviewer := cfg.Agents.Reviewer.Model
	developerActive, reviewerWaiting := false, false
	for _, t := range tasks {
		agent, model := "Developer", developer
		if t.Status == "verifying" {
			agent, model = "Reviewer", reviewer
			reviewerWaiting = true
		}
		if t.Status == "running" {
			developerActive = true
		}
		out.Tasks = append(out.Tasks, BoardTask{
			ID: t.ID, Title: t.Title, Status: t.Status, Lane: taskLane(t.Status),
			Agent: agent, AgentModel: model, Attempts: t.AttemptCount,
		})
	}

	budget, err := db.GetBudget(ctx, db, runID)
	if err == nil {
		var used int64
		for _, t := range tasks {
			used += int64(t.AttemptCount)
		}
		percent := 0
		if budget.MaxAttempts > 0 {
			percent = int(used * 100 / budget.MaxAttempts)
		}
		out.Budget = &BoardBudget{AttemptsUsed: used, AttemptsMax: budget.MaxAttempts, Percent: percent, InputTokens: budget.UsedInputTokens, OutputTokens: budget.UsedOutputTokens, CostUSD: budget.UsedCost}
	} else if !errors.Is(err, storage.ErrNotFound) {
		return out, err
	}

	planner := cfg.Agents.Architect.Model
	plannerState := "idle"
	if run.Status == "planning" || run.Status == "awaiting_plan_approval" {
		plannerState = "active"
	}
	developerState := "idle"
	if developerActive {
		developerState = "active"
	}
	reviewerState := "idle"
	if reviewerWaiting {
		reviewerState = "waiting"
	}
	out.Agents = append(out.Agents,
		BoardAgent{ID: "X", Role: "Planner", Model: planner, State: plannerState, Authority: "advisory"},
		BoardAgent{ID: "Y", Role: "Developer", Model: developer, State: developerState, Authority: "advisory"},
		BoardAgent{ID: "R", Role: "Reviewer", Model: reviewer, State: reviewerState, Authority: "advisory"},
	)

	if attentionStatuses[run.Status] {
		out.NeedsAttention = true
		out.AttentionReasons = append(out.AttentionReasons, run.Status)
	}
	if out.Quarantine.RunOpen > 0 {
		out.NeedsAttention = true
		out.AttentionReasons = append(out.AttentionReasons, "open_execution_incident")
	}
	if out.Quarantine.DomainOpen > 0 {
		out.NeedsAttention = true
		out.AttentionReasons = append(out.AttentionReasons, "open_domain_incident")
	}

	if ev, lerr := db.LastEvent(ctx, db, runID); lerr == nil {
		out.LastEvent = &BoardEvent{Type: ev.Type, Actor: ev.Actor, Provenance: classifyEvent(ev.Type, ev.Actor), At: ev.CreatedAt}
	} else if !errors.Is(lerr, storage.ErrNotFound) {
		return out, lerr
	}
	return out, nil
}

func (s *Server) handleBoard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "run id is required"})
		return
	}
	board, err := buildBoard(r.Context(), s.db, s.cfg, s.workspace, id)
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

// ChronicleEntry is one read-only row of the merged timeline.
type ChronicleEntry struct {
	At         string `json:"at"`
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Actor      string `json:"actor"`
	Provenance string `json:"provenance"`
	Detail     string `json:"detail,omitempty"`
}

type Chronicle struct {
	RunID   string           `json:"run_id"`
	Entries []ChronicleEntry `json:"entries"`
	// Truncated declares that the projection does not show every entry; Missing
	// lists the evidence sources that were cut. The UI must never present a
	// truncated timeline as complete.
	Truncated bool     `json:"truncated"`
	Missing   []string `json:"missing,omitempty"`
}

type EvidenceRef struct {
	Ref    string `json:"ref"`
	Commit string `json:"commit"`
}

type EvidenceManifest struct {
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

type EvidenceEffect struct {
	Kind     string `json:"kind"`
	Resource string `json:"resource"`
	State    string `json:"state"`
	Identity string `json:"identity"`
}

type EvidenceView struct {
	RunID        string               `json:"run_id"`
	Available    bool                 `json:"available"`
	Reason       string               `json:"reason,omitempty"`
	Checkpoint   *EvidenceRef         `json:"checkpoint"`
	Candidate    *EvidenceRef         `json:"candidate"`
	Settlement   *EvidenceRef         `json:"settlement"`
	Manifest     EvidenceManifest     `json:"manifest"`
	Effects      []EvidenceEffect     `json:"effects"`
	Incidents    []string             `json:"incidents"`
	Verification verification.Summary `json:"verification"`
	Fencing      FencingView          `json:"fencing"`
}

// FencingView is deliberately unavailable to the web process: the host
// authority file is not on a trusted read path here. Missing host state is
// reported, never inferred as clean.
type FencingView struct {
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

// buildChronology merges events, reviewer records and execution effects/results
// into one read-only timeline. Nothing is executed or replayed.
func buildChronology(ctx context.Context, db *storage.DB, runID string) (Chronicle, error) {
	out := Chronicle{RunID: runID, Entries: []ChronicleEntry{}}
	if _, err := db.GetRun(ctx, db, runID); err != nil {
		return out, err
	}
	events, err := db.ListEventsAfter(ctx, db, runID, 0, 2000)
	if err != nil {
		return out, err
	}
	for _, ev := range events {
		out.Entries = append(out.Entries, ChronicleEntry{At: ev.CreatedAt, Kind: "event", Title: ev.Type, Actor: ev.Actor, Provenance: classifyEvent(ev.Type, ev.Actor)})
	}
	attempts, err := db.AttemptsForRun(ctx, runID)
	if err != nil {
		return out, err
	}
	for _, a := range attempts {
		reviews, err := db.ListReviews(ctx, db, a.ID)
		if err != nil {
			return out, err
		}
		for _, r := range reviews {
			out.Entries = append(out.Entries, ChronicleEntry{At: r.CreatedAt, Kind: "review", Title: "review " + r.Verdict, Actor: r.Reviewer, Provenance: ProvenanceAgentClaim, Detail: r.Rationale})
		}
	}
	intents, err := db.ExecutionIntentsForRun(ctx, runID)
	if err != nil {
		return out, err
	}
	for _, i := range intents {
		effects, err := db.ListExecutionEffects(ctx, i.ID)
		if err != nil {
			return out, err
		}
		for _, e := range effects {
			out.Entries = append(out.Entries, ChronicleEntry{At: e.UpdatedAt, Kind: "effect", Title: e.Kind + ": " + e.Resource, Actor: "controller", Provenance: ProvenanceRuntimeObserved, Detail: e.State})
		}
		if r, err := db.GetExecutionResult(ctx, i.ID); err == nil {
			out.Entries = append(out.Entries, ChronicleEntry{At: r.CreatedAt, Kind: "result", Title: "result " + i.Outcome, Actor: "controller", Provenance: ProvenanceRuntimeObserved, Detail: r.CandidateCommit})
		} else if !errors.Is(err, storage.ErrNotFound) {
			return out, err
		}
	}
	manifests, err := verification.ManifestsForRun(ctx, db, runID)
	if err != nil {
		return out, err
	}
	for _, m := range manifests {
		out.Entries = append(out.Entries, ChronicleEntry{At: m.CreatedAt, Kind: "verification", Title: "verification " + m.Status, Actor: "controller", Provenance: ProvenanceControllerTransition, Detail: "manifest " + m.ManifestHash})
	}
	decisions, err := verification.DecisionsForRun(ctx, db, runID)
	if err != nil {
		return out, err
	}
	for _, d := range decisions {
		provenance := ProvenanceOwnerDecision
		if d.Actor != verification.ActorOwner {
			provenance = ProvenanceControllerTransition
		}
		out.Entries = append(out.Entries, ChronicleEntry{At: d.CreatedAt, Kind: "decision", Title: d.Kind, Actor: d.Actor, Provenance: provenance, Detail: d.Reason})
	}
	sortChronicle(out.Entries)
	if len(out.Entries) > 2000 {
		out.Entries = out.Entries[:2000]
		out.Truncated = true
		out.Missing = append(out.Missing, "chronology_truncated")
	}
	return out, nil
}

func sortChronicle(entries []ChronicleEntry) {
	if len(entries) < 2 {
		return
	}
	// Stable sort by timestamp, then kind/title for deterministic order.
	for i := 1; i < len(entries); i++ {
		for j := i; j > 0; j-- {
			a, b := entries[j-1], entries[j]
			less := a.At > b.At || (a.At == b.At && (a.Kind > b.Kind || (a.Kind == b.Kind && a.Title > b.Title)))
			if !less {
				break
			}
			entries[j-1], entries[j] = entries[j], entries[j-1]
		}
	}
}

// buildEvidence exposes authoritative controller proofs only: checkpoint,
// candidate, settlement and observed effects. The evidence store manifest is
// not mounted in the dashboard process, so it is reported unavailable.
func buildEvidence(ctx context.Context, db *storage.DB, runID string) (EvidenceView, error) {
	out := EvidenceView{RunID: runID, Effects: []EvidenceEffect{}, Incidents: []string{}, Manifest: EvidenceManifest{Available: false, Reason: "evidence store not configured for the dashboard"}, Fencing: FencingView{Available: false, Reason: "host runtime authority is not accessible from the web process"}}
	if _, err := db.GetRun(ctx, db, runID); err != nil {
		return out, err
	}
	summary, err := verification.SummaryForRun(ctx, db, runID)
	if err != nil {
		return out, err
	}
	out.Verification = summary
	intents, err := db.ExecutionIntentsForRun(ctx, runID)
	if err != nil {
		return out, err
	}
	if len(intents) == 0 {
		out.Reason = "no execution intent"
		return out, nil
	}
	for _, i := range intents {
		if out.Checkpoint == nil && i.CheckpointRef != "" {
			out.Checkpoint = &EvidenceRef{Ref: i.CheckpointRef, Commit: i.CheckpointCommit}
		}
		if i.Outcome != "" {
			out.Settlement = &EvidenceRef{Ref: i.Outcome, Commit: i.Evidence}
		}
		effects, err := db.ListExecutionEffects(ctx, i.ID)
		if err != nil {
			return out, err
		}
		for _, e := range effects {
			out.Effects = append(out.Effects, EvidenceEffect{Kind: e.Kind, Resource: e.Resource, State: e.State, Identity: e.Identity})
		}
		if r, err := db.GetExecutionResult(ctx, i.ID); err == nil {
			out.Available = true
			out.Candidate = &EvidenceRef{Ref: r.CandidateRef, Commit: r.CandidateCommit}
		} else if !errors.Is(err, storage.ErrNotFound) {
			return out, err
		}
	}
	open, err := db.UnresolvedExecutionIncidents(ctx)
	if err != nil {
		return out, err
	}
	intentIDs := make(map[string]bool, len(intents))
	for _, i := range intents {
		intentIDs[i.ID] = true
	}
	for _, inc := range open {
		if intentIDs[inc.IntentID] {
			out.Incidents = append(out.Incidents, inc.Code)
		}
	}
	if !out.Available {
		out.Reason = "no execution result"
	}
	return out, nil
}

func (s *Server) handleChronology(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "run id is required"})
		return
	}
	chronicle, err := buildChronology(r.Context(), s.db, id)
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, chronicle)
}

func (s *Server) handleEvidence(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "run id is required"})
		return
	}
	evidence, err := buildEvidence(r.Context(), s.db, id)
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, evidence)
}
