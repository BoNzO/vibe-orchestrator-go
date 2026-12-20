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
	domainRoot := ""
	if scoped, ok := d.journal.(interface{ RuntimeDomainRoot() string }); ok {
		domainRoot = scoped.RuntimeDomainRoot()
		if domainRoot != "" && (!filepath.IsAbs(domainRoot) || filepath.Clean(domainRoot) != domainRoot) {
			return resolver.Inventory{}, errors.New("discovery: noncanonical runtime domain root")
		}
	}
	if err := privateRoot(d.root); err != nil {
		return resolver.Inventory{}, err
	}
	rootedJournal, rooted := d.journal.(interface {
		AuthorizedRoot(context.Context, string) (string, error)
	})
	rootCache := make(map[string]string)
	rootFor := func(runID string) (string, error) {
		if !rooted {
			return "", nil
		}
		if runID == "" {
			return "", errors.New("discovery: missing run identity for root authorization")
		}
		if root, ok := rootCache[runID]; ok {
			return root, nil
		}
		root, err := rootedJournal.AuthorizedRoot(ctx, runID)
		if err != nil || root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root {
			return "", fmt.Errorf("discovery: run %s root is not authorized", runID)
		}
		rootCache[runID] = root
		return root, nil
	}
	currentRoot, err := rootFor(i.RunID)
	if err != nil {
		return resolver.Inventory{}, err
	}
	mapPath := func(runID, path string) (string, error) {
		if !rooted {
			return d.localWorkspace(path)
		}
		root, err := rootFor(runID)
		if err != nil {
			return "", err
		}
		host, err := pathUnderRunRoot(path, root)
		if err != nil {
			return "", err
		}
		if root == currentRoot {
			return d.localWorkspace(host)
		}
		return host, nil
	}
	if mapped, err := mapPath(i.RunID, i.Workspace); err != nil {
		return resolver.Inventory{}, err
	} else {
		i.Workspace = mapped
	}
	pending, err := d.journal.Pending(ctx)
	if err != nil {
		return resolver.Inventory{}, err
	}
	for n := range pending {
		mapped, err := mapPath(pending[n].RunID, pending[n].Workspace)
		if err != nil {
			return resolver.Inventory{}, err
		}
		pending[n].Workspace = mapped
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
	inDomain := make(map[string]bool, len(history))
	materialized := make(map[string]bool, len(history))
	foundCurrent := false
	checkpointsByWorkspace := make(map[string][]workspace.Checkpoint)
	var unrecordedCheckpoints []workspace.Checkpoint
	var results []Result
	for _, past := range history {
		if past.ID == "" || known[past.ID].ID != "" || past.Workspace == "" {
			return resolver.Inventory{}, errors.New("discovery: ambiguous intent history")
		}
		pastRoot, err := rootFor(past.RunID)
		if err != nil {
			return resolver.Inventory{}, err
		}
		mapped, err := mapPath(past.RunID, past.Workspace)
		if err != nil {
			return resolver.Inventory{}, err
		}
		past.Workspace = mapped
		known[past.ID] = past
		if rooted {
			materialized[past.ID] = pastRoot == currentRoot
			inDomain[past.ID] = pastRoot == currentRoot
		} else {
			materialized[past.ID] = true
			inDomain[past.ID] = runtimeDomainContains(domainRoot, past.Workspace)
		}
		effects, err := d.journal.Effects(ctx, past.ID)
		if err != nil {
			return resolver.Inventory{}, err
		}
		ledger[past.ID] = make(map[string]Effect, len(effects))
		for _, effect := range effects {
			if effect.Kind == "runtime" && !acknowledgedRuntimeEffect(past, effect) {
				return resolver.Inventory{}, errors.New("discovery: remote operation lacks acknowledgement; fencing required")
			}
			if effect.Kind == "staging" || effect.Kind == "output" {
				mapped, err := mapPath(past.RunID, effect.Resource)
				if err != nil {
					return resolver.Inventory{}, err
				}
				effect.Resource = mapped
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
		if !materialized[past.ID] {
			if verifier, ok := d.journal.(interface {
				VerifyHistorical(context.Context, string) error
			}); ok {
				if err := verifier.VerifyHistorical(ctx, past.ID); err != nil {
					return resolver.Inventory{}, fmt.Errorf("discovery: historical verification: %w", err)
				}
			}
		}
		if past.CheckpointRef != "" {
			cp := effectAt(ledger[past.ID], "checkpoint", past.CheckpointRef)
			if cp.Kind != "checkpoint" || cp.ExpectedIdentity != past.CheckpointCommit || cp.State != "observed" || cp.Identity != past.CheckpointCommit {
				return resolver.Inventory{}, errors.New("discovery: checkpoint not bound to effect ledger")
			}
			if materialized[past.ID] {
				if err := addCheckpoint(checkpointsByWorkspace, past.Workspace, workspace.Checkpoint{Ref: past.CheckpointRef, Commit: past.CheckpointCommit}); err != nil {
					return resolver.Inventory{}, err
				}
			}
		} else if past.Phase == "prepared" || past.Phase == "settled" {
			ref, err := workspace.ExpectedCheckpointRef(past.RunID, past.ID)
			if err != nil {
				return resolver.Inventory{}, err
			}
			if cp := effectAt(ledger[past.ID], "checkpoint", ref); cp.Kind == "checkpoint" {
				if cp.ExpectedIdentity == "" || (cp.State == "observed" && cp.Identity != cp.ExpectedIdentity) {
					return resolver.Inventory{}, errors.New("discovery: invalid unrecorded checkpoint")
				}
				if !materialized[past.ID] {
					continue
				}
				local, err := mapPath(past.RunID, past.Workspace)
				if err != nil {
					return resolver.Inventory{}, err
				}
				present, err := workspace.InspectExpectedCheckpoint(ctx, local, past.RunID, past.ID, cp.ExpectedIdentity)
				if err != nil || (!present && cp.State == "observed") {
					return resolver.Inventory{}, errors.New("discovery: unrecorded checkpoint changed")
				}
				if present {
					if err := addCheckpoint(checkpointsByWorkspace, past.Workspace, workspace.Checkpoint{Ref: ref, Commit: cp.ExpectedIdentity}); err != nil {
						return resolver.Inventory{}, err
					}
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
			outputPath, _, err := outputForMode(past, ledger[past.ID], d.observer, materialized[past.ID])
			if err != nil {
				return resolver.Inventory{}, fmt.Errorf("discovery: result output: %w", err)
			}
			output := effectAt(ledger[past.ID], "output", outputPath)
			if past.Phase != "settled" || claim.IntentID != past.ID || claim.Evidence == "" || candidate.Kind != "candidate" || candidate.State != "observed" || candidate.ExpectedIdentity != past.CheckpointCommit || candidate.Identity != claim.CandidateCommit || output.Kind != "output" || output.State != "observed" || output.ExpectedIdentity != claim.OutputHash || output.Identity != claim.OutputHash {
				return resolver.Inventory{}, errors.New("discovery: result not bound to candidate and output effects")
			}
			if materialized[past.ID] {
				if err := workspace.VerifyCandidateCommit(ctx, past.Workspace, past.RunID, claim.CandidateRef, claim.CandidateCommit, past.CheckpointCommit); err != nil {
					return resolver.Inventory{}, err
				}
				if err := addCheckpoint(checkpointsByWorkspace, past.Workspace, workspace.Checkpoint{Ref: claim.CandidateRef, Commit: claim.CandidateCommit}); err != nil {
					return resolver.Inventory{}, err
				}
			}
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
			if !materialized[past.ID] {
				if effect.Resource == "" || effect.ExpectedIdentity != past.CheckpointCommit || (effect.State != "observed" && effect.State != "expected") || (effect.State == "observed" && effect.Identity == "") {
					return resolver.Inventory{}, errors.New("discovery: historical candidate not bound to checkpoint")
				}
				continue
			}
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
				if err := addCheckpoint(checkpointsByWorkspace, past.Workspace, workspace.Checkpoint{Ref: effect.Resource, Commit: commit}); err != nil {
					return resolver.Inventory{}, err
				}
				if err := d.journal.ObserveEffect(ctx, past.ID, "candidate", effect.Resource, commit); err != nil {
					return resolver.Inventory{}, err
				}
				continue
			}
			outputPath, _, err := outputForMode(past, ledger[past.ID], d.observer, materialized[past.ID])
			if err != nil {
				return resolver.Inventory{}, fmt.Errorf("discovery: candidate output: %w", err)
			}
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
			if err := addCheckpoint(checkpointsByWorkspace, past.Workspace, workspace.Checkpoint{Ref: effect.Resource, Commit: effect.Identity}); err != nil {
				return resolver.Inventory{}, err
			}
		}
	}
	if !foundCurrent {
		return resolver.Inventory{}, errors.New("discovery: current intent absent from history")
	}
	stage, _, err := stageForMode(i, ledger[i.ID], d.observer, true)
	if err != nil {
		return resolver.Inventory{}, err
	}
	parent := ""
	if stage != "" {
		parent = filepath.Dir(stage)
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
	}
	var entries []os.DirEntry
	if parent != "" {
		entries, err = os.ReadDir(parent)
		if err != nil {
			return resolver.Inventory{}, err
		}
	}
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
			pastStage, _, stageErr := stageForMode(past, ledger[past.ID], d.observer, materialized[past.ID])
			if stageErr != nil || pastStage == "" || filepath.Dir(pastStage) != parent || e.Name() != filepath.Base(pastStage) {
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
				historicalRoots = append(historicalRoots, pastStage)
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
		stagePath, stageEffect, err := stageForMode(past, ledger[past.ID], d.observer, materialized[past.ID])
		if err != nil {
			return resolver.Inventory{}, err
		}
		if stagePath == "" || !materialized[past.ID] {
			continue
		}
		if stageEffect.State == "observed" && !seenStages[past.ID] {
			if err := validateOwnedStage(stagePath, past.ID); err != nil {
				return resolver.Inventory{}, err
			}
			seenStages[past.ID] = true
			if past.ID != i.ID {
				historicalRoots = append(historicalRoots, stagePath)
			}
		}
	}
	// DA-01: every stage parent that owns a journaled stage is scanned, not
	// only the current run's parent. Unknown objects under those authorized
	// roots remain fail-closed.
	stageParents := map[string]map[string]bool{}
	for _, past := range history {
		stagePath, _, err := stageForMode(past, ledger[past.ID], d.observer, materialized[past.ID])
		if err != nil {
			return resolver.Inventory{}, err
		}
		if stagePath == "" || !materialized[past.ID] {
			continue
		}
		parent := filepath.Dir(stagePath)
		if stageParents[parent] == nil {
			stageParents[parent] = map[string]bool{}
		}
		stageParents[parent][filepath.Base(stagePath)] = true
	}
	for parent, allowed := range stageParents {
		entries, err := os.ReadDir(parent)
		if err != nil {
			return resolver.Inventory{}, err
		}
		for _, entry := range entries {
			if entry.Name() == ".outputs" {
				if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || privateRoot(filepath.Join(parent, ".outputs")) != nil {
					return resolver.Inventory{}, errors.New("discovery: unsafe output root")
				}
				continue
			}
			if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !allowed[entry.Name()] {
				return resolver.Inventory{}, errors.New("discovery: unknown staging effect")
			}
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
	outputs, err := d.verifyOutputsFor(ctx, parent, history, ledger, materialized)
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
		if past.ID != "" && !inDomain[past.ID] {
			return resolver.Inventory{}, errors.New("discovery: retained container outside current runtime domain")
		}
		containerStage := ""
		if past.ID != "" {
			containerStage, _, _ = stageForMode(past, ledger[past.ID], d.observer, materialized[past.ID])
		}
		if past.ID == "" || c.Stage != containerStage || (past.ID == i.ID && len(roots) != 1) {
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
		if !inDomain[past.ID] {
			// Disposable runtime domains share the durable campaign journal but
			// not their container namespace. Historical artifacts and checkpoints
			// remain auditable; only this domain's containers are retained here.
			continue
		}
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
	roots = uniqueSorted(roots)
	historicalRoots = uniqueSorted(historicalRoots)
	slices.SortFunc(containers, func(a, b podmanruntime.RetainedEffect) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(results, func(a, b Result) int { return strings.Compare(a.IntentID, b.IntentID) })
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
	return d.verifyOutputsFor(ctx, parent, history, ledger, nil)
}

func (d *Discovery) verifyOutputsFor(ctx context.Context, _ string, history []recovery.Intent, ledger map[string]map[string]Effect, materialized map[string]bool) ([]capturedOutput, error) {
	expected := make(map[string]capturedOutput)
	roots := make(map[string]bool)
	local := func(id string) bool { return materialized == nil || materialized[id] }
	for _, past := range history {
		stagePath, _, stageErr := stageForMode(past, ledger[past.ID], d.observer, local(past.ID))
		if stageErr != nil {
			return nil, stageErr
		}
		if stagePath != "" && local(past.ID) {
			outRoot := filepath.Join(filepath.Dir(stagePath), ".outputs")
			if _, err := os.Lstat(outRoot); err == nil {
				roots[outRoot] = true
			}
		}
		path, effect, err := outputForMode(past, ledger[past.ID], d.observer, local(past.ID))
		if err != nil {
			return nil, err
		}
		for _, row := range ledger[past.ID] {
			if row.Kind == "output" && canonicalPathKey(row.Resource) != canonicalPathKey(path) {
				return nil, errors.New("discovery: multiple output resources for intent")
			}
		}
		if effect.Kind != "output" {
			continue
		}
		if effect.State != "expected" && effect.State != "observed" {
			return nil, errors.New("discovery: uncertain output effect")
		}
		if !filepath.IsAbs(path) || filepath.Clean(path) != path {
			return nil, errors.New("discovery: noncanonical output path")
		}
		if len(effect.ExpectedIdentity) != 64 || strings.Trim(effect.ExpectedIdentity, "0123456789abcdef") != "" {
			return nil, errors.New("discovery: invalid output digest")
		}
		if effect.State == "observed" && effect.Identity != effect.ExpectedIdentity {
			return nil, errors.New("discovery: output identity differs from expectation")
		}
		if !local(past.ID) {
			continue
		}
		expected[path] = capturedOutput{past.ID, path, effect.ExpectedIdentity}
		roots[filepath.Dir(path)] = true
	}
	for root := range roots {
		if err := privateRoot(root); err != nil {
			return nil, err
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			path := filepath.Join(root, entry.Name())
			if _, ok := expected[path]; !ok || !entry.Type().IsRegular() {
				return nil, errors.New("discovery: unjournaled or unsafe output")
			}
		}
	}
	paths := make([]string, 0, len(expected))
	for path := range expected {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	var outputs []capturedOutput
	for _, path := range paths {
		want := expected[path]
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
				return nil, errors.New("discovery: output observation not durable")
			}
		}
		outputs = append(outputs, want)
	}
	return outputs, nil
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
func runtimeDomainContains(root, path string) bool {
	if root == "" {
		return true
	}
	if path == "" || !filepath.IsAbs(path) {
		return false
	}
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (d *Discovery) localWorkspace(p string) (string, error) {
	if o, ok := d.observer.(interface{ WorkspacePath(string) (string, error) }); ok {
		return o.WorkspacePath(p)
	}
	return p, nil
}

// pathUnderRunRoot maps a durable resource (host path or guest /fence view)
// into the canonical root authorized for its own run, rejecting escapes.
func pathUnderRunRoot(path, root string) (string, error) {
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return "", errors.New("discovery: noncanonical authorized resource path")
	}
	if path == root || pathWithin(root, path) {
		return path, nil
	}
	const guestRoot = "/fence"
	if path == guestRoot || strings.HasPrefix(path, guestRoot+string(filepath.Separator)) {
		rel := strings.TrimPrefix(path, guestRoot)
		rel = strings.TrimPrefix(rel, string(filepath.Separator))
		if rel == "" {
			return root, nil
		}
		if filepath.IsAbs(rel) || filepath.Clean(rel) != rel || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", errors.New("discovery: authorized resource escapes guest root")
		}
		return filepath.Join(root, rel), nil
	}
	return "", errors.New("discovery: resource outside authorized run root")
}

func pathWithin(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func canonicalPathKey(resource string) string {
	const marker = "/stages/"
	if i := strings.LastIndex(resource, marker); i >= 0 {
		return resource[i+len(marker):]
	}
	return resource
}

// addCheckpoint records one private ref per workspace for the Git audit.
// Several settled intents (a worker and its isolated reviewers) legitimately
// share one candidate ref and commit; identical repeats collapse to one audit
// entry, while any conflicting commit for the same ref stays fail-closed.
func addCheckpoint(checkpoints map[string][]workspace.Checkpoint, root string, cp workspace.Checkpoint) error {
	for _, existing := range checkpoints[root] {
		if existing.Ref != cp.Ref {
			continue
		}
		if existing.Commit != cp.Commit {
			return fmt.Errorf("discovery: conflicting checkpoint %s", cp.Ref)
		}
		return nil
	}
	checkpoints[root] = append(checkpoints[root], cp)
	return nil
}

// effectAt looks a ledger row up by exact resource first, then by the
// view-independent canonical key, so host and guest auditors agree.
func effectAt(m map[string]Effect, kind, resource string) Effect {
	if e := m[kind+"\x00"+resource]; e.Kind != "" {
		return e
	}
	return m[kind+"\x00"+canonicalPathKey(resource)]
}

func stageFor(past recovery.Intent, ledger map[string]Effect, observer Observer) (string, Effect, error) {
	return stageForMode(past, ledger, observer, true)
}

func stageForMode(past recovery.Intent, ledger map[string]Effect, observer Observer, requirePhysical bool) (string, Effect, error) {
	var found Effect
	var path string
	for _, e := range ledger {
		if e.Kind != "staging" {
			continue
		}
		if found.Kind != "" && path != e.Resource {
			return "", Effect{}, errors.New("discovery: multiple staging resources for intent")
		}
		found, path = e, e.Resource
	}
	if found.Kind == "" {
		return "", Effect{}, nil
	}
	if found.State != "expected" && found.State != "observed" {
		return "", Effect{}, errors.New("discovery: invalid staging state")
	}
	if err := validateStagePath(path, past.ID, requirePhysical && found.State == "observed"); err != nil {
		return "", Effect{}, err
	}
	return path, found, nil
}

// validateStagePath validates identity and, when the effect is observed,
// physical materialization. An expected stage may not exist yet; an observed
// stage must be a canonical private directory.
func validateStagePath(path, intentID string, requirePhysical bool) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return errors.New("discovery: noncanonical staging path")
	}
	h := sha256.Sum256([]byte(intentID))
	if filepath.Base(path) != hex.EncodeToString(h[:]) {
		return errors.New("discovery: staging path does not match intent identity")
	}
	parent := filepath.Dir(path)
	if _, err := os.Lstat(parent); err == nil {
		if err := privateRoot(parent); err != nil {
			return err
		}
		actual, err := filepath.EvalSymlinks(parent)
		if err != nil || actual != parent {
			return errors.New("discovery: staging parent is not canonical")
		}
	} else if requirePhysical {
		return errors.New("discovery: staging parent missing")
	}
	if info, err := os.Lstat(path); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0077 != 0 {
			return errors.New("discovery: staging path is not a private directory")
		}
		actual, err := filepath.EvalSymlinks(path)
		if err != nil || actual != path {
			return errors.New("discovery: staging path is not canonical")
		}
	} else if requirePhysical {
		return errors.New("discovery: observed staging missing")
	}
	return nil
}

func validateOwnedStage(path, intentID string) error {
	return validateStagePath(path, intentID, true)
}

func outputFor(past recovery.Intent, ledger map[string]Effect, observer Observer) (string, Effect, error) {
	return outputForMode(past, ledger, observer, true)
}

func outputForMode(past recovery.Intent, ledger map[string]Effect, observer Observer, requirePhysical bool) (string, Effect, error) {
	stage, _, err := stageForMode(past, ledger, observer, requirePhysical)
	if err != nil {
		return "", Effect{}, err
	}
	expectedPath := ""
	if stage != "" {
		expectedPath = filepath.Join(filepath.Dir(stage), ".outputs", filepath.Base(stage)+".jsonl")
	}
	for _, e := range ledger {
		if e.Kind != "output" {
			continue
		}
		if expectedPath == "" || canonicalPathKey(e.Resource) != canonicalPathKey(expectedPath) {
			return "", Effect{}, errors.New("discovery: output path differs from intent identity")
		}
		return e.Resource, e, nil
	}
	if expectedPath == "" {
		return "", Effect{}, nil
	}
	return expectedPath, Effect{}, nil
}

func uniqueSorted(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, v := range in {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return out
}
