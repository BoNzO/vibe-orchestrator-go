// Package discovery inventories the current intent and retained historical
// effects in one dedicated offline runtime domain.
package discovery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/resolver"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// Journal is implemented by sqlitejournal.Journal. Pending must be exhaustive.
type Journal interface {
	Pending(context.Context) ([]recovery.Intent, error)
	History(context.Context) ([]recovery.Intent, error)
	Effects(context.Context, string) ([]Effect, error)
	Result(context.Context, string) (Result, bool, error)
	ObserveEffect(context.Context, string, string, string, string) error
}

// Effect is the recovery-relevant projection of a durable ledger row.
type Effect struct {
	Kind, Resource, ExpectedIdentity, State, Identity string
}

// Result is the immutable SQLite claim checked against direct Git and output
// observation. Evidence bytes are verified separately by the resolver.
type Result struct {
	IntentID, CandidateRef, CandidateCommit, OutputHash, Evidence string
}

// Observer is implemented by the concrete offline launcher.
type Observer interface {
	StagePath(string) string
	ObserveRetainedAll(context.Context, []recovery.Intent) ([]podmanruntime.RetainedEffect, error)
}

// Discovery accepts journaled historical checkpoints, stages, containers and
// output. Candidate refs and ambiguous partial effects block reconciliation.
// Caller must hold recovery's control/source locks and exclude external writers
// and in-flight runtime commands. No cleanup or automatic settlement occurs here.
type Discovery struct {
	journal  Journal
	observer Observer
	root     string
	aborted  interface {
		VerifyAborted(context.Context, recovery.Intent, string) error
	}
}

// BindAbortedVerifier supplies the already constructed trusted preservation
// verifier. Without it, historical aborted candidates fail closed.
func (d *Discovery) BindAbortedVerifier(v interface {
	VerifyAborted(context.Context, recovery.Intent, string) error
}) {
	d.aborted = v
}

type record struct {
	Version         int                            `json:"version"`
	Intent          recovery.Intent                `json:"intent"`
	Roots           []string                       `json:"roots"`
	HistoricalRoots []string                       `json:"historical_roots"`
	Containers      []podmanruntime.RetainedEffect `json:"containers"`
	Outputs         []capturedOutput               `json:"outputs"`
	Results         []Result                       `json:"results"`
}

type capturedOutput struct {
	IntentID, Path, SHA256 string
}

// New requires a pre-existing private directory outside source and staging.
func New(j Journal, o Observer, root string) (*Discovery, error) {
	if j == nil || o == nil {
		return nil, errors.New("discovery: missing dependency")
	}
	if err := privateRoot(root); err != nil {
		return nil, err
	}
	return &Discovery{journal: j, observer: o, root: root}, nil
}

func privateRoot(root string) error {
	actual, err := filepath.EvalSymlinks(root)
	if err != nil || !filepath.IsAbs(root) || actual != root {
		return errors.New("discovery: noncanonical root")
	}
	s, err := os.Stat(root)
	if err != nil || !s.IsDir() || s.Mode().Perm()&0077 != 0 {
		return errors.New("discovery: root not private")
	}
	return nil
}

func overlap(a, b string) bool {
	within := func(a, b string) bool {
		r, e := filepath.Rel(a, b)
		return e == nil && r != ".." && !filepath.IsAbs(r) && !strings.HasPrefix(r, ".."+string(filepath.Separator))
	}
	return within(a, b) || within(b, a)
}

// Discover matches resolver.Discover. The durable record is published before
// returning its digest; subsequent scans must produce identical records.
func (d *Discovery) Discover(ctx context.Context, i recovery.Intent) (resolver.Inventory, error) {
	return d.discover(ctx, i, true, i.CheckpointCommit)
}

// AuditIdle checks retained effects before a new admission, while the caller
// holds the control and source locks. It never grants launch authority.
func (d *Discovery) AuditIdle(ctx context.Context, source string) error {
	if err := privateRoot(d.root); err != nil {
		return err
	}
	pending, err := d.journal.Pending(ctx)
	if err != nil {
		return err
	}
	if len(pending) != 0 {
		return errors.New("discovery: unresolved intent before idle audit")
	}
	history, err := d.journal.History(ctx)
	if err != nil {
		return err
	}
	if len(history) != 0 {
		last := history[len(history)-1]
		if last.Phase != "settled" {
			return errors.New("discovery: historical workspace or phase mismatch")
		}
		_, err := d.discover(ctx, last, false, "")
		if err != nil {
			return err
		}
		if last.Workspace == source {
			return nil
		}
		if err := privateRoot(source); err != nil {
			return err
		}
		if overlap(source, last.Workspace) || overlap(source, d.root) || overlap(source, filepath.Dir(d.observer.StagePath("idle-preflight"))) {
			return errors.New("discovery: separate source overlaps historical effects")
		}
		for n := len(history) - 2; n >= 0; n-- {
			if history[n].Workspace == source {
				if history[n].Phase != "settled" {
					return errors.New("discovery: source has unresolved historical intent")
				}
				_, err := d.discover(ctx, history[n], false, "")
				return err
			}
		}
		return workspace.VerifyJournaledCheckpoints(ctx, source, nil, "")
	}
	stage := d.observer.StagePath("idle-preflight")
	parent := filepath.Dir(stage)
	if err := privateRoot(parent); err != nil {
		return err
	}
	if overlap(parent, source) || overlap(parent, d.root) || overlap(d.root, source) {
		return errors.New("discovery: overlapping idle roots")
	}
	entries, err := os.ReadDir(parent)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() != ".outputs" || !entry.IsDir() || privateRoot(filepath.Join(parent, ".outputs")) != nil {
			return errors.New("discovery: unknown idle staging effect")
		}
		outputs, err := os.ReadDir(filepath.Join(parent, ".outputs"))
		if err != nil || len(outputs) != 0 {
			return errors.New("discovery: unknown idle output")
		}
	}
	if err := workspace.VerifyJournaledCheckpoints(ctx, source, nil, ""); err != nil {
		return err
	}
	containers, err := d.observer.ObserveRetainedAll(ctx, nil)
	if err != nil || len(containers) != 0 {
		return errors.New("discovery: unknown idle container or uncertain runtime")
	}
	return ctx.Err()
}

func (d *Discovery) discover(ctx context.Context, i recovery.Intent, requirePending bool, expectedHead string) (resolver.Inventory, error) {
	if err := ctx.Err(); err != nil {
		return resolver.Inventory{}, err
	}
	if err := privateRoot(d.root); err != nil {
		return resolver.Inventory{}, err
	}
	pending, err := d.journal.Pending(ctx)
	if err != nil {
		return resolver.Inventory{}, err
	}
	if (requirePending && (len(pending) != 1 || pending[0] != i)) || (!requirePending && len(pending) != 0) {
		return resolver.Inventory{}, errors.New("discovery: journal mismatch or multiple intents")
	}
	history, err := d.journal.History(ctx)
	if err != nil {
		return resolver.Inventory{}, err
	}
	known := make(map[string]recovery.Intent, len(history))
	ledger := make(map[string]map[string]Effect, len(history))
	foundCurrent := false
	checkpointsByWorkspace := make(map[string][]workspace.Checkpoint)
	var unrecordedCheckpoints []workspace.Checkpoint
	var results []Result
	for _, past := range history {
		if past.ID == "" || known[past.ID].ID != "" || past.Workspace == "" {
			return resolver.Inventory{}, errors.New("discovery: ambiguous intent history")
		}
		known[past.ID] = past
		effects, err := d.journal.Effects(ctx, past.ID)
		if err != nil {
			return resolver.Inventory{}, err
		}
		ledger[past.ID] = make(map[string]Effect, len(effects))
		for _, effect := range effects {
			if effect.Kind == "runtime" && !acknowledgedRuntimeEffect(past, effect) {
				return resolver.Inventory{}, errors.New("discovery: remote operation lacks acknowledgement; fencing required")
			}
			key := effect.Kind + "\x00" + effect.Resource
			if ledger[past.ID][key].Kind != "" || effect.Resource == "" || (effect.State != "expected" && effect.State != "observed" && effect.State != "absent") {
				return resolver.Inventory{}, errors.New("discovery: invalid effect ledger")
			}
			ledger[past.ID][key] = effect
			// Alias the guest/host twin of a path resource so both views find the
			// same row without changing exact-match semantics.
			if alias := effect.Kind + "\x00" + canonicalPathKey(effect.Resource); alias != key && ledger[past.ID][alias].Kind == "" {
				ledger[past.ID][alias] = effect
			}
		}
		if past.ID == i.ID {
			foundCurrent = past == i
		}
		if past.CheckpointRef != "" {
			cp := effectAt(ledger[past.ID], "checkpoint", past.CheckpointRef)
			if cp.Kind != "checkpoint" || cp.ExpectedIdentity != past.CheckpointCommit || cp.State != "observed" || cp.Identity != past.CheckpointCommit {
				return resolver.Inventory{}, errors.New("discovery: checkpoint not bound to effect ledger")
			}
			checkpointsByWorkspace[past.Workspace] = append(checkpointsByWorkspace[past.Workspace], workspace.Checkpoint{Ref: past.CheckpointRef, Commit: past.CheckpointCommit})
		} else if past.Phase == "prepared" || past.Phase == "settled" {
			ref, err := workspace.ExpectedCheckpointRef(past.RunID, past.ID)
			if err != nil {
				return resolver.Inventory{}, err
			}
			if cp := effectAt(ledger[past.ID], "checkpoint", ref); cp.Kind == "checkpoint" {
				if cp.ExpectedIdentity == "" || (cp.State == "observed" && cp.Identity != cp.ExpectedIdentity) {
					return resolver.Inventory{}, errors.New("discovery: invalid unrecorded checkpoint")
				}
				local, err := d.localWorkspace(past.Workspace)
				if err != nil {
					return resolver.Inventory{}, err
				}
				present, err := workspace.InspectExpectedCheckpoint(ctx, local, past.RunID, past.ID, cp.ExpectedIdentity)
				if err != nil || (!present && cp.State == "observed") {
					return resolver.Inventory{}, errors.New("discovery: unrecorded checkpoint changed")
				}
				if present {
					checkpointsByWorkspace[past.Workspace] = append(checkpointsByWorkspace[past.Workspace], workspace.Checkpoint{Ref: ref, Commit: cp.ExpectedIdentity})
				}
				if present && cp.State == "expected" {
					unrecordedCheckpoints = append(unrecordedCheckpoints, workspace.Checkpoint{Ref: ref, Commit: cp.ExpectedIdentity})
				}
			}
		} else {
			return resolver.Inventory{}, errors.New("discovery: missing historical checkpoint")
		}
		claim, found, err := d.journal.Result(ctx, past.ID)
		if err != nil {
			return resolver.Inventory{}, err
		}
		if found {
			candidate := effectAt(ledger[past.ID], "candidate", claim.CandidateRef)
			outputPath := filepath.Join(filepath.Dir(d.observer.StagePath(past.ID)), ".outputs", filepath.Base(d.observer.StagePath(past.ID))+".jsonl")
			output := effectAt(ledger[past.ID], "output", outputPath)
			if past.Phase != "settled" || claim.IntentID != past.ID || claim.Evidence == "" || candidate.Kind != "candidate" || candidate.State != "observed" || candidate.ExpectedIdentity != past.CheckpointCommit || candidate.Identity != claim.CandidateCommit || output.Kind != "output" || output.ExpectedIdentity != claim.OutputHash {
				return resolver.Inventory{}, errors.New("discovery: result not bound to candidate and output effects")
			}
			if err := workspace.VerifyCandidateCommit(ctx, past.Workspace, past.RunID, claim.CandidateRef, claim.CandidateCommit, past.CheckpointCommit); err != nil {
				return resolver.Inventory{}, err
			}
			checkpointsByWorkspace[past.Workspace] = append(checkpointsByWorkspace[past.Workspace], workspace.Checkpoint{Ref: claim.CandidateRef, Commit: claim.CandidateCommit})
			results = append(results, claim)
		}
		currentCandidates := 0
		for _, effect := range effects {
			if effect.Kind != "candidate" {
				continue
			}
			if found {
				if effect.Resource != claim.CandidateRef {
					return resolver.Inventory{}, errors.New("discovery: extra candidate effect")
				}
				continue
			}
			currentCandidates++
			if currentCandidates == 1 && effect.State == "expected" && (past.Phase == "authorized" && past == i || past.Phase == "settled") {
				present, err := workspace.CandidateRefPresent(ctx, past.Workspace, past.RunID, past.ID)
				if err != nil {
					return resolver.Inventory{}, err
				}
				if !present {
					if past.Phase == "settled" {
						settled, ok := d.journal.(interface {
							AbortedSettlement(context.Context, string) (string, bool, error)
						})
						if !ok || d.aborted == nil {
							return resolver.Inventory{}, errors.New("discovery: aborted evidence authority unavailable")
						}
						evidence, aborted, err := settled.AbortedSettlement(ctx, past.ID)
						if err != nil || !aborted || evidence == "" {
							return resolver.Inventory{}, errors.New("discovery: historical candidate not verified aborted")
						}
						if err := d.aborted.VerifyAborted(ctx, past, evidence); err != nil {
							return resolver.Inventory{}, err
						}
					}
					// The import has not published its ref. Preserve the stage and
					// output, and settle as aborted without inventing a commit.
					continue
				}
				scoped, ok := d.journal.(interface {
					CandidateScope(context.Context, string, string) ([]string, error)
				})
				if !ok {
					return resolver.Inventory{}, errors.New("discovery: candidate scope authority unavailable")
				}
				allowed, err := scoped.CandidateScope(ctx, past.ID, past.RunID)
				if err != nil {
					return resolver.Inventory{}, err
				}
				commit, err := workspace.ReadCandidateRef(ctx, past.Workspace, past.RunID, past.ID)
				if err != nil || commit == "" || effect.ExpectedIdentity != past.CheckpointCommit {
					return resolver.Inventory{}, errors.New("discovery: candidate identity uncertain")
				}
				if err := workspace.VerifyCandidateCommit(ctx, past.Workspace, past.RunID, effect.Resource, commit, past.CheckpointCommit); err != nil {
					return resolver.Inventory{}, err
				}
				if err := workspace.VerifyCandidateScope(ctx, past.Workspace, past.CheckpointCommit, commit, allowed); err != nil {
					return resolver.Inventory{}, err
				}
				checkpointsByWorkspace[past.Workspace] = append(checkpointsByWorkspace[past.Workspace], workspace.Checkpoint{Ref: effect.Resource, Commit: commit})
				if err := d.journal.ObserveEffect(ctx, past.ID, "candidate", effect.Resource, commit); err != nil {
					return resolver.Inventory{}, err
				}
				continue
			}
			outputPath := filepath.Join(filepath.Dir(d.observer.StagePath(past.ID)), ".outputs", filepath.Base(d.observer.StagePath(past.ID))+".jsonl")
			output := effectAt(ledger[past.ID], "output", outputPath)
			if past != i || past.Phase != "authorized" || currentCandidates != 1 || effect.State != "observed" || effect.ExpectedIdentity != past.CheckpointCommit || output.Kind != "output" || output.State != "observed" || output.Identity != output.ExpectedIdentity {
				all := make([]string, 0, len(ledger[past.ID]))
				for k, v := range ledger[past.ID] {
					all = append(all, v.Kind+"/"+v.State+" "+k)
				}
				return resolver.Inventory{}, fmt.Errorf("discovery: candidate without verified current output intent=%s candidate=%s/%s output=%s/%s want=%s identity=%s rows=%v", past.ID, effect.State, effect.ExpectedIdentity, output.Kind, output.State, outputPath, output.Identity, all)
			}
			if err := workspace.VerifyCandidateCommit(ctx, past.Workspace, past.RunID, effect.Resource, effect.Identity, past.CheckpointCommit); err != nil {
				return resolver.Inventory{}, err
			}
			checkpointsByWorkspace[past.Workspace] = append(checkpointsByWorkspace[past.Workspace], workspace.Checkpoint{Ref: effect.Resource, Commit: effect.Identity})
		}
	}
	if !foundCurrent {
		return resolver.Inventory{}, errors.New("discovery: current intent absent from history")
	}
	stage := d.observer.StagePath(i.ID)
	parent := filepath.Dir(stage)
	if err := privateRoot(parent); err != nil {
		return resolver.Inventory{}, err
	}
	if overlap(parent, i.Workspace) || overlap(parent, d.root) || overlap(d.root, i.Workspace) {
		return resolver.Inventory{}, errors.New("discovery: overlapping roots")
	}
	h := sha256.Sum256([]byte(i.ID))
	if filepath.Join(parent, hex.EncodeToString(h[:])) != stage {
		return resolver.Inventory{}, errors.New("discovery: stage identity mismatch")
	}
	entries, err := os.ReadDir(parent)
	if err != nil {
		return resolver.Inventory{}, err
	}
	roots := []string{}
	historicalRoots := []string{}
	seenStages := make(map[string]bool, len(history))
	for _, e := range entries {
		if e.Name() == ".outputs" {
			if !e.IsDir() || e.Type()&os.ModeSymlink != 0 || privateRoot(filepath.Join(parent, ".outputs")) != nil {
				return resolver.Inventory{}, errors.New("discovery: unsafe output root")
			}
			continue
		}
		if !e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			return resolver.Inventory{}, errors.New("discovery: unknown staging effect")
		}
		matched := false
		for _, past := range history {
			pastStage := d.observer.StagePath(past.ID)
			if e.Name() != filepath.Base(pastStage) {
				continue
			}
			if past.Phase != "authorized" && past.Phase != "settled" {
				return resolver.Inventory{}, errors.New("discovery: staging before authorization")
			}
			entry := effectAt(ledger[past.ID], "staging", pastStage)
			if entry.Kind != "staging" || entry.ExpectedIdentity != past.CheckpointCommit {
				return resolver.Inventory{}, errors.New("discovery: unjournaled staging effect")
			}
			if past.ID == i.ID {
				roots = append(roots, stage)
			} else {
				historicalRoots = append(historicalRoots, d.observer.StagePath(past.ID))
			}
			seenStages[past.ID] = true
			matched = true
			break
		}
		if !matched {
			return resolver.Inventory{}, errors.New("discovery: unknown staging effect")
		}
	}
	for _, past := range history {
		stageEffect := effectAt(ledger[past.ID], "staging", d.observer.StagePath(past.ID))
		if stageEffect.Kind == "staging" && stageEffect.State == "observed" && !seenStages[past.ID] {
			return resolver.Inventory{}, errors.New("discovery: observed staging missing")
		}
	}
	for hostRoot, checkpoints := range checkpointsByWorkspace {
		root, err := d.localWorkspace(hostRoot)
		if err != nil {
			return resolver.Inventory{}, err
		}
		head := ""
		if hostRoot == i.Workspace {
			head = expectedHead
		}
		if err := workspace.VerifyJournaledCheckpoints(ctx, root, checkpoints, head); err != nil {
			return resolver.Inventory{}, fmt.Errorf("discovery: checkpoint audit %s (%d refs): %w", root, len(checkpoints), err)
		}
	}
	if _, ok := checkpointsByWorkspace[i.Workspace]; !ok {
		local, err := d.localWorkspace(i.Workspace)
		if err != nil {
			return resolver.Inventory{}, err
		}
		if err := workspace.VerifyJournaledCheckpoints(ctx, local, nil, expectedHead); err != nil {
			return resolver.Inventory{}, err
		}
	}
	for _, cp := range unrecordedCheckpoints {
		if err := d.journal.ObserveEffect(ctx, i.ID, "checkpoint", cp.Ref, cp.Commit); err != nil {
			return resolver.Inventory{}, err
		}
	}
	outputs, err := d.verifyOutputs(ctx, parent, history, ledger)
	if err != nil {
		return resolver.Inventory{}, err
	}
	containers, err := d.observer.ObserveRetainedAll(ctx, history)
	if err != nil {
		return resolver.Inventory{}, err
	}
	seenContainers := make(map[string]bool, len(containers))
	for _, c := range containers {
		past := known[c.IntentID]
		if past.ID == "" || c.Stage != d.observer.StagePath(past.ID) || (past.ID == i.ID && len(roots) != 1) {
			return resolver.Inventory{}, errors.New("discovery: container without matching stage")
		}
		if past.ID != i.ID && !slices.Contains(historicalRoots, c.Stage) {
			return resolver.Inventory{}, errors.New("discovery: historical container stage missing")
		}
		resource := "vibe-" + filepath.Base(c.Stage)
		effect := effectAt(ledger[c.IntentID], "container", resource)
		if effect.Kind != "container" || effect.ExpectedIdentity == "" {
			keys := make([]string, 0, len(ledger[c.IntentID]))
			for k, v := range ledger[c.IntentID] {
				keys = append(keys, k+"="+v.Kind+"/"+v.State)
			}
			return resolver.Inventory{}, fmt.Errorf("discovery: unjournaled container intent=%s resource=%q stage=%q ledger=%v", c.IntentID, resource, c.Stage, keys)
		}
		if effect.State == "expected" {
			if err := d.journal.ObserveEffect(ctx, c.IntentID, "container", resource, c.ID); err != nil {
				return resolver.Inventory{}, err
			}
			rows, err := d.journal.Effects(ctx, c.IntentID)
			if err != nil {
				return resolver.Inventory{}, err
			}
			matched := false
			for _, row := range rows {
				matched = matched || (row.Kind == "container" && row.Resource == resource && row.State == "observed" && row.Identity == c.ID)
			}
			if !matched {
				return resolver.Inventory{}, errors.New("discovery: container identity not durable")
			}
		} else if effect.Identity != c.ID {
			return resolver.Inventory{}, errors.New("discovery: container identity changed")
		}
		seenContainers[c.IntentID] = true
	}
	for _, past := range history {
		for _, effect := range ledger[past.ID] {
			if effect.Kind == "container" && !seenContainers[past.ID] {
				return resolver.Inventory{}, errors.New("discovery: expected or observed container missing")
			}
		}
	}
	// An authorized intent without a stage is provably pre-export only when
	// the scheduler's claim is verified and no external expectation beyond
	// the checkpoint was recorded. Mock or legacy journals remain ambiguous.
	if i.Phase == "authorized" && len(roots) != 1 {
		preExport := true
		for _, e := range ledger[i.ID] {
			if e.Kind != "checkpoint" {
				preExport = false
			}
		}
		claimed, ok := d.journal.(interface {
			VerifiedAttemptClaim(context.Context, string, string) (bool, error)
		})
		if !ok || !preExport {
			return resolver.Inventory{}, errors.New("discovery: authorized stage missing")
		}
		valid, err := claimed.VerifiedAttemptClaim(ctx, i.ID, i.RunID)
		if err != nil || !valid {
			return resolver.Inventory{}, errors.New("discovery: authorized no-stage claim uncertain")
		}
	}
	// A stage without a container can be a partial export; preserve it without
	// claiming successful execution. The caller must exclude delayed create.
	rec := record{3, i, roots, historicalRoots, containers, outputs, results}
	b, err := json.Marshal(rec)
	if err != nil {
		return resolver.Inventory{}, err
	}
	hash := sha256.Sum256(b)
	id := hex.EncodeToString(hash[:])
	if err := d.publish(ctx, id, b); err != nil {
		return resolver.Inventory{}, err
	}
	return resolver.Inventory{Roots: roots, Effects: id}, nil
}

func acknowledgedRuntimeEffect(i recovery.Intent, e Effect) bool {
	if e.State == "observed" {
		return e.Identity != ""
	}
	if e.State != "absent" || !strings.HasPrefix(e.Identity, "sha256:") || len(e.Identity) != 71 {
		return false
	}
	if _, err := hex.DecodeString(strings.TrimPrefix(e.Identity, "sha256:")); err != nil {
		return false
	}
	h := sha256.Sum256([]byte(i.ID))
	suffix := hex.EncodeToString(h[:12])
	name, relay := "vibe-m2-"+suffix, "vibe-m2-relay-"+suffix
	return (e.Resource == "network:"+name && e.ExpectedIdentity == "internal-bridge") ||
		(e.Resource == "network-create:"+name && e.ExpectedIdentity == name) ||
		(e.Resource == "relay:"+relay && strings.HasPrefix(e.ExpectedIdentity, "sha256:") && len(e.ExpectedIdentity) == 71) ||
		(e.Resource == "relay-create:"+relay && e.ExpectedIdentity == relay)
}

func (d *Discovery) verifyOutputs(ctx context.Context, parent string, history []recovery.Intent, ledger map[string]map[string]Effect) ([]capturedOutput, error) {
	root := filepath.Join(parent, ".outputs")
	expected := make(map[string]capturedOutput)
	for _, past := range history {
		path := filepath.Join(root, filepath.Base(d.observer.StagePath(past.ID))+".jsonl")
		for _, effect := range ledger[past.ID] {
			if effect.Kind == "output" && canonicalPathKey(effect.Resource) != canonicalPathKey(path) {
				return nil, errors.New("discovery: output path differs from intent identity")
			}
		}
		if effect := effectAt(ledger[past.ID], "output", path); effect.Kind == "output" {
			if len(effect.ExpectedIdentity) != 64 || strings.Trim(effect.ExpectedIdentity, "0123456789abcdef") != "" {
				return nil, errors.New("discovery: invalid output digest")
			}
			expected[path] = capturedOutput{past.ID, path, effect.ExpectedIdentity}
		}
	}
	if _, err := os.Lstat(root); errors.Is(err, os.ErrNotExist) && len(expected) == 0 {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if err := privateRoot(root); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var outputs []capturedOutput
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		want, ok := expected[path]
		if !ok || !entry.Type().IsRegular() {
			return nil, errors.New("discovery: unjournaled or unsafe output")
		}
		st, err := os.Lstat(path)
		if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > 8<<20 {
			return nil, errors.New("discovery: unsafe output file")
		}
		b, err := os.ReadFile(path)
		if err != nil || len(b) > 8<<20 {
			return nil, errors.New("discovery: output unreadable")
		}
		hash := sha256.Sum256(b)
		if hex.EncodeToString(hash[:]) != want.SHA256 {
			return nil, errors.New("discovery: output digest mismatch")
		}
		effect := effectAt(ledger[want.IntentID], "output", path)
		if effect.State == "expected" {
			if err := d.journal.ObserveEffect(ctx, want.IntentID, "output", path, want.SHA256); err != nil {
				return nil, err
			}
			rows, err := d.journal.Effects(ctx, want.IntentID)
			if err != nil {
				return nil, err
			}
			verified := false
			for _, row := range rows {
				verified = verified || (row.Kind == "output" && row.Resource == path && row.State == "observed" && row.Identity == want.SHA256)
			}
			if !verified {
				return nil, errors.New("discovery: output identity not durable")
			}
		} else if effect.Identity != want.SHA256 {
			return nil, errors.New("discovery: output identity changed")
		}
		outputs = append(outputs, want)
		delete(expected, path)
	}
	if len(expected) != 0 {
		return nil, errors.New("discovery: expected output missing")
	}
	return outputs, ctx.Err()
}

func (d *Discovery) publish(ctx context.Context, id string, b []byte) (err error) {
	f, err := os.CreateTemp(d.root, ".effect-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.Remove(f.Name())) }()
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	path := filepath.Join(d.root, id+".json")
	if err := os.Link(f.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	s, err := os.Lstat(path)
	if err != nil || !s.Mode().IsRegular() || s.Mode().Perm()&0077 != 0 || s.Size() != int64(len(b)) {
		return errors.New("discovery: unsafe effect record")
	}
	r, err := os.Open(path)
	if err != nil {
		return err
	}
	got, err := io.ReadAll(io.LimitReader(r, int64(len(b))+1))
	if err = errors.Join(err, r.Close()); err != nil {
		return err
	}
	if !bytes.Equal(got, b) {
		return errors.New("discovery: effect record mismatch")
	}
	dir, err := os.Open(d.root)
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

// canonicalPathKey removes the host/guest prefix from a path-keyed effect
// resource. Host and guest components describe the same stages tree with
// different roots (/var/... vs /fence), so the ledger must key them by the
// identity below the stages root. Non-path resources (refs, names) are kept.
// localWorkspace maps a journaled host workspace to this process's view.
func (d *Discovery) localWorkspace(p string) (string, error) {
	if o, ok := d.observer.(interface{ WorkspacePath(string) (string, error) }); ok {
		return o.WorkspacePath(p)
	}
	return p, nil
}

func canonicalPathKey(resource string) string {
	const marker = "/stages/"
	if i := strings.LastIndex(resource, marker); i >= 0 {
		return resource[i+len(marker):]
	}
	return resource
}

// effectAt looks a ledger row up by exact resource first, then by the
// view-independent canonical key, so host and guest auditors agree.
func effectAt(m map[string]Effect, kind, resource string) Effect {
	if e := m[kind+"\x00"+resource]; e.Kind != "" {
		return e
	}
	return m[kind+"\x00"+canonicalPathKey(resource)]
}
