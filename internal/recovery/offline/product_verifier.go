package offline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/resolver"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// ProductVerifier is the production host-side verifier for authority effects
// and settlement evidence. It reads the same authoritative journal and the
// trusted evidence store; it never accepts a guest-provided hash as proof.
type ProductVerifier struct {
	db                *storage.DB
	resolver          *resolver.Resolver
	roots             []string
	guestRoot         string
	guestHostRoot     string
	campaignID        string
	authorizedRunRoot map[string]string
}

func NewProductVerifier(db *storage.DB, proofs string, roots ...string) (*ProductVerifier, error) {
	if db == nil || proofs == "" || len(roots) == 0 {
		return nil, errors.New("offline product verifier: missing dependency or artifact roots")
	}
	for _, root := range roots {
		if !filepath.IsAbs(root) || filepath.Clean(root) != root {
			return nil, errors.New("offline product verifier: noncanonical artifact root")
		}
	}
	// Verification only needs the evidence store. Resolution remains owned by
	// the pipeline's trusted discovery adapter.
	r, err := resolver.New(proofs, func(context.Context, recovery.Intent) (resolver.Inventory, error) {
		return resolver.Inventory{}, errors.New("offline product verifier: discovery is not available")
	}, resolver.DefaultMaxEntries, resolver.DefaultMaxBytes)
	if err != nil {
		return nil, err
	}
	return &ProductVerifier{db: db, resolver: r, roots: roots}, nil
}

// WithGuestMapping binds the guest-visible artifact root to a trusted host root.
// Guest resources under guestRoot are read from hostRoot; anything that escapes
// that directory, or any other trusted root, is rejected before verification.
func (v *ProductVerifier) WithGuestMapping(guestRoot, hostRoot string) (*ProductVerifier, error) {
	if v == nil {
		return nil, errors.New("offline product verifier: nil verifier")
	}
	if guestRoot == "" || !filepath.IsAbs(guestRoot) || filepath.Clean(guestRoot) != guestRoot || guestRoot == string(filepath.Separator) {
		return nil, errors.New("offline product verifier: invalid guest artifact root")
	}
	if hostRoot == "" || !filepath.IsAbs(hostRoot) || filepath.Clean(hostRoot) != hostRoot {
		return nil, errors.New("offline product verifier: invalid host artifact root")
	}
	inside := false
	for _, root := range v.roots {
		rel, err := filepath.Rel(root, hostRoot)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			inside = true
			break
		}
	}
	if !inside {
		return nil, errors.New("offline product verifier: host artifact root outside trusted roots")
	}
	v.guestRoot, v.guestHostRoot = guestRoot, hostRoot
	return v, nil
}

// WithCampaignRoots binds the verifier to the durable authorized-root registry
// of one campaign. The current run must already have its exact canonical root
// and fixture identity registered; historical intents may map only through a
// root registered for their own run in the same campaign.
func (v *ProductVerifier) WithCampaignRoots(ctx context.Context, campaignID, runID, currentRoot, fixtureIdentity string) (*ProductVerifier, error) {
	if v == nil || v.db == nil || campaignID == "" || runID == "" || fixtureIdentity == "" {
		return nil, errors.New("offline product verifier: invalid campaign root binding")
	}
	if err := validateRunRoot(currentRoot); err != nil {
		return nil, errors.New("offline product verifier: noncanonical current campaign root")
	}
	if !v.hasTrustedRoot(currentRoot) {
		return nil, errors.New("offline product verifier: current campaign root outside trusted roots")
	}
	if v.guestHostRoot != "" && v.guestHostRoot != currentRoot {
		return nil, errors.New("offline product verifier: campaign root differs from guest mapping")
	}
	rows, err := v.db.CampaignAuthorizedRoots(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("offline product verifier: campaign roots: %w", err)
	}
	authorized := make(map[string]string, len(rows))
	currentFound := false
	for _, row := range rows {
		if row.CampaignID != campaignID || row.RunID == "" || row.FixtureIdentity == "" {
			return nil, errors.New("offline product verifier: malformed campaign root row")
		}
		if err := validateRunRoot(row.Root); err != nil {
			return nil, errors.New("offline product verifier: noncanonical campaign root")
		}
		if _, exists := authorized[row.RunID]; exists {
			return nil, errors.New("offline product verifier: duplicate campaign run root")
		}
		authorized[row.RunID] = row.Root
		if row.RunID == runID {
			if row.Root != currentRoot || row.FixtureIdentity != fixtureIdentity {
				return nil, errors.New("offline product verifier: campaign root identity mismatch")
			}
			currentFound = true
		}
	}
	if !currentFound {
		return nil, errors.New("offline product verifier: current run root is not registered")
	}
	v.campaignID = campaignID
	v.authorizedRunRoot = authorized
	return v, nil
}

func (v *ProductVerifier) hasTrustedRoot(root string) bool {
	for _, candidate := range v.roots {
		if candidate == root {
			return true
		}
	}
	return false
}

func validateRunRoot(root string) error {
	if root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root || root == string(filepath.Separator) {
		return errors.New("offline product verifier: invalid campaign root")
	}
	return nil
}

// AuthorizedRoot returns the exact canonical fixture root registered for one
// run. In campaign mode only runs present in the durable authorized-root
// registry are accepted; without a campaign binding the single configured
// root (or the bound guest host root) is required.
func (v *ProductVerifier) AuthorizedRoot(runID string) (string, error) {
	if v == nil || runID == "" {
		return "", errors.New("offline product verifier: invalid authorized root query")
	}
	if v.campaignID != "" {
		root, ok := v.authorizedRunRoot[runID]
		if !ok {
			return "", errors.New("offline product verifier: run root is not authorized")
		}
		return root, nil
	}
	if v.guestHostRoot != "" {
		return v.guestHostRoot, nil
	}
	if len(v.roots) == 1 {
		return v.roots[0], nil
	}
	return "", errors.New("offline product verifier: run root authority ambiguous")
}

// VerifyHistorical re-reads a historical intent's durable effects through its
// own authorized campaign root. It never accepts a guest path claim and keeps
// result/candidate/output bindings mandatory; foreign disposed-domain container
// identities remain scoped by the discovery runtime-domain rule.
func (v *ProductVerifier) VerifyHistorical(ctx context.Context, intentID string) error {
	if v == nil || v.db == nil || intentID == "" {
		return errors.New("offline product verifier: invalid historical verification")
	}
	i, err := v.db.GetExecutionIntent(ctx, intentID)
	if err != nil {
		return err
	}
	if i.Phase != "settled" {
		return errors.New("offline product verifier: historical intent is not settled")
	}
	workspaceRoot, err := v.historicalArtifact(i.RunID, i.Workspace, true)
	if err != nil {
		return fmt.Errorf("offline product verifier: historical workspace: %w", err)
	}
	if i.CheckpointRef != "" {
		commit, err := gitOutput(ctx, workspaceRoot, "rev-parse", "--verify", i.CheckpointRef)
		if err != nil || commit != i.CheckpointCommit {
			return errors.New("offline product verifier: historical checkpoint mismatch")
		}
	}
	effects, err := v.db.ListExecutionEffects(ctx, intentID)
	if err != nil {
		return err
	}
	var candidateFound, outputFound bool
	for _, effect := range effects {
		switch effect.Kind {
		case "staging":
			if effect.State == "expected" {
				continue
			}
			if effect.State != "observed" || effect.Identity != effect.ExpectedIdentity || effect.ExpectedIdentity != i.CheckpointCommit {
				return errors.New("offline product verifier: historical staging binding mismatch")
			}
			stage, err := v.historicalArtifact(i.RunID, effect.Resource, true)
			if err != nil {
				return fmt.Errorf("offline product verifier: historical staging: %w", err)
			}
			info, err := os.Stat(stage)
			if err != nil || !info.IsDir() {
				return errors.New("offline product verifier: historical staging missing")
			}
		case "output":
			if effect.State != "observed" || effect.Identity == "" || effect.Identity != effect.ExpectedIdentity {
				return errors.New("offline product verifier: historical output binding mismatch")
			}
			output, err := v.historicalArtifact(i.RunID, effect.Resource, false)
			if err != nil {
				return fmt.Errorf("offline product verifier: historical output: %w", err)
			}
			raw, err := os.ReadFile(output)
			if err != nil || len(raw) > 8<<20 {
				return errors.New("offline product verifier: historical output unreadable")
			}
			sum := sha256.Sum256(raw)
			if hex.EncodeToString(sum[:]) != effect.Identity {
				return errors.New("offline product verifier: historical output digest mismatch")
			}
			outputFound = true
		case "candidate":
			if effect.State == "expected" {
				continue
			}
			if effect.State != "observed" || effect.Identity == "" || effect.ExpectedIdentity != i.CheckpointCommit {
				return errors.New("offline product verifier: historical candidate binding mismatch")
			}
			if _, err := gitOutput(ctx, workspaceRoot, "cat-file", "-t", effect.Identity); err != nil {
				return errors.New("offline product verifier: historical candidate commit missing")
			}
			if err := workspace.VerifyCandidateCommit(ctx, workspaceRoot, i.RunID, effect.Resource, effect.Identity, i.CheckpointCommit); err != nil {
				return err
			}
			candidateFound = true
		case "container", "runtime", "checkpoint":
			// Checkpoint and retained runtime identities are checked by durable
			// effect bindings and discovery's current-domain inventory.
		default:
			return errors.New("offline product verifier: unsupported historical effect")
		}
	}
	result, err := v.db.GetExecutionResult(ctx, intentID)
	if errors.Is(err, storage.ErrNotFound) {
		if candidateFound && outputFound {
			return errors.New("offline product verifier: historical result missing for candidate/output")
		}
		return nil
	}
	if err != nil {
		return err
	}
	if result.IntentID != intentID || result.CandidateCommit == "" || result.OutputHash == "" || result.Evidence == "" || result.Evidence != i.Evidence {
		return errors.New("offline product verifier: historical result binding mismatch")
	}
	var candidateOK, outputOK bool
	for _, effect := range effects {
		if effect.Kind == "candidate" && effect.State == "observed" && effect.Resource == result.CandidateRef && effect.Identity == result.CandidateCommit && effect.ExpectedIdentity == i.CheckpointCommit {
			candidateOK = true
		}
		if effect.Kind == "output" && effect.State == "observed" && effect.Identity == result.OutputHash && effect.ExpectedIdentity == result.OutputHash {
			outputOK = true
		}
	}
	if !candidateOK || !outputOK {
		return errors.New("offline product verifier: historical result not bound to candidate and output effects")
	}
	return nil
}

func (v *ProductVerifier) historicalArtifact(runID, resource string, dir bool) (string, error) {
	root, err := v.AuthorizedRoot(runID)
	if err != nil {
		return "", err
	}
	path, err := v.runResource(runID, resource)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || !pathInside(root, path) {
		return "", errors.New("offline product verifier: historical artifact outside authorized root")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return "", errors.New("offline product verifier: noncanonical historical artifact target")
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || (dir && !info.IsDir()) || (!dir && (!info.Mode().IsRegular() || info.Size() > 8<<20)) {
		return "", errors.New("offline product verifier: unsafe historical artifact")
	}
	return path, nil
}

func (v *ProductVerifier) runResource(runID, resource string) (string, error) {
	if v.campaignID != "" {
		return v.MapRunResource(runID, resource)
	}
	return v.MapResource(resource)
}

// MapRunResource resolves one journaled resource using the root registered for
// its own run. Guest paths are translated through that run's fixture root, so
// historical /fence resources never map into the current slot's fixture.
func (v *ProductVerifier) MapRunResource(runID, resource string) (string, error) {
	if v == nil || runID == "" || resource == "" || strings.ContainsRune(resource, 0) {
		return "", errors.New("offline product verifier: invalid run artifact path")
	}
	root, ok := v.authorizedRunRoot[runID]
	if !ok {
		return "", errors.New("offline product verifier: run root is not authorized")
	}
	path, err := v.mapGuestResource(resource, root)
	if err != nil {
		return "", err
	}
	if !pathInside(root, path) {
		return "", errors.New("offline product verifier: artifact outside trusted roots")
	}
	return path, nil
}

func (v *ProductVerifier) mapGuestResource(resource, hostRoot string) (string, error) {
	path := resource
	if v.guestRoot != "" && (resource == v.guestRoot || strings.HasPrefix(resource, v.guestRoot+string(filepath.Separator))) {
		relative := strings.TrimPrefix(resource, v.guestRoot)
		relative = strings.TrimPrefix(relative, string(filepath.Separator))
		if relative != "" {
			clean := filepath.Clean(relative)
			if filepath.IsAbs(relative) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
				return "", errors.New("offline product verifier: artifact escapes guest root")
			}
			relative = clean
		}
		path = hostRoot
		if relative != "" {
			path = filepath.Join(hostRoot, relative)
		}
	}
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return "", fmt.Errorf("offline product verifier: noncanonical artifact path %q", path)
	}
	return path, nil
}

func pathInside(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// MapResource resolves an authorized guest resource to its host path. A path
// outside the configured guest root is treated as an already-host path and is
// still bounded by the trusted roots. Filesystem identity is checked separately
// by safeArtifact before reading artifact bytes.
func (v *ProductVerifier) MapResource(resource string) (string, error) {
	if v == nil || resource == "" || strings.ContainsRune(resource, 0) {
		return "", errors.New("offline product verifier: invalid artifact path")
	}
	path, err := v.mapGuestResource(resource, v.guestHostRoot)
	if err != nil {
		return "", err
	}
	for _, root := range v.roots {
		if pathInside(root, path) {
			return path, nil
		}
	}
	return "", errors.New("offline product verifier: artifact outside trusted roots")
}

// VerifyEffect admits one observed effect. The trust chain is explicit: the
// trusted launcher/observer attests existence, intent ownership, state and
// immutable identity with the runtime before calling ObserveEffect (I69/I88,
// recovery discovery I84); this verifier then enforces the ledger side of the
// contract - the intent is authorized/settled, an expected effect with the
// same kind and resource is bound to it, and a container/runtime identity is
// an immutable 64-hex identifier. It never re-implements the runtime probe.
func (v *ProductVerifier) VerifyEffect(ctx context.Context, intentID, kind, resource, identity string) error {
	intent, err := v.db.GetExecutionIntent(ctx, intentID)
	if err != nil {
		return err
	}
	if intent.Phase != "authorized" && intent.Phase != "settled" {
		return fmt.Errorf("offline product verifier: intent is %s", intent.Phase)
	}
	effects, err := v.db.ListExecutionEffects(ctx, intentID)
	if err != nil {
		return err
	}
	mapped, mapErr := resource, error(nil)
	if kind == "output" || kind == "staging" {
		mapped, mapErr = v.MapResource(resource)
	}
	found := false
	for _, effect := range effects {
		if effect.Kind != kind || effect.State != "expected" {
			continue
		}
		match := effect.Resource == resource || (mapErr == nil && effect.Resource == mapped)
		if !match && (kind == "output" || kind == "staging") {
			// StorageJournal maps guest resources before verifying. Accept the
			// durable logical resource as well as its mapped host path.
			if effectPath, err := v.MapResource(effect.Resource); err == nil && effectPath == resource {
				match = true
			}
		}
		if match {
			found = true
			break
		}
	}
	if !found {
		return errors.New("offline product verifier: unbound expected effect")
	}
	switch kind {
	case "output":
		if mapErr != nil {
			return mapErr
		}
		if err := v.safeArtifact(mapped, false); err != nil {
			return err
		}
		raw, err := os.ReadFile(mapped)
		if err != nil {
			return fmt.Errorf("offline product verifier: output artifact: %w", err)
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != identity {
			return errors.New("offline product verifier: output hash mismatch")
		}
	case "staging":
		if mapErr != nil {
			return mapErr
		}
		if err := v.safeArtifact(mapped, true); err != nil {
			return err
		}
		info, err := os.Stat(mapped)
		if err != nil || !info.IsDir() {
			return errors.New("offline product verifier: staging artifact missing")
		}
		if identity != intent.CheckpointCommit {
			return errors.New("offline product verifier: staging identity mismatch")
		}
	case "candidate":
		workspace, err := v.MapWorkspace(intent.Workspace)
		if err != nil {
			return err
		}
		commit, err := gitOutput(ctx, workspace, "rev-parse", "--verify", resource)
		if err != nil || strings.TrimSpace(commit) != identity {
			return errors.New("offline product verifier: candidate ref mismatch")
		}
		if _, err := gitOutput(ctx, workspace, "cat-file", "-t", identity); err != nil {
			return errors.New("offline product verifier: candidate commit missing")
		}
	case "container", "runtime":
		if len(identity) != 64 {
			return errors.New("offline product verifier: runtime identity is not immutable")
		}
		if _, err := hex.DecodeString(identity); err != nil {
			return errors.New("offline product verifier: runtime identity is not hexadecimal")
		}
		// A started container's resource names the container id it was
		// created from: the observed identity must be that same id, never a
		// different (even well-formed) one. Other runtime resources name a
		// logical object (network, relay) whose id is generated on create.
		if kind == "runtime" {
			if cid, ok := strings.CutPrefix(resource, "start:"); ok && cid != identity {
				return errors.New("offline product verifier: runtime identity belongs to another container")
			}
		}
	default:
		return errors.New("offline product verifier: unsupported effect kind")
	}
	return nil
}

func (v *ProductVerifier) VerifySettlement(ctx context.Context, intentID, outcome, evidence string) error {
	if outcome != "reconciled" && outcome != "aborted" {
		return errors.New("offline product verifier: invalid settlement outcome")
	}
	i, err := v.db.GetExecutionIntent(ctx, intentID)
	if err != nil {
		return err
	}
	intent := recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: i.Phase, Revision: i.Revision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit}
	if err := v.resolver.Verify(ctx, intent, evidence); err != nil {
		return fmt.Errorf("offline product verifier: settlement evidence: %w", err)
	}
	return nil
}

func (v *ProductVerifier) safeArtifact(path string, dir bool) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return errors.New("offline product verifier: noncanonical artifact path")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return errors.New("offline product verifier: noncanonical artifact target")
	}
	inside := false
	for _, root := range v.roots {
		rel, err := filepath.Rel(root, path)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			inside = true
			break
		}
	}
	if !inside {
		return errors.New("offline product verifier: artifact outside trusted roots")
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || (dir && !info.IsDir()) || (!dir && (!info.Mode().IsRegular() || info.Size() > 8<<20)) {
		return errors.New("offline product verifier: unsafe artifact")
	}
	return nil
}

func gitOutput(ctx context.Context, root string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
	raw, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

var _ interface {
	VerifyEffect(context.Context, string, string, string, string) error
	VerifySettlement(context.Context, string, string, string) error
} = (*ProductVerifier)(nil)

var _ = filepath.Separator

// MapWorkspace resolves a logical workspace and requires a canonical directory
// inside the trusted artifact roots before host Git commands can read it.
func (v *ProductVerifier) MapWorkspace(logical string) (string, error) {
	path, err := v.MapResource(logical)
	if err != nil {
		return "", err
	}
	if err := v.safeArtifact(path, true); err != nil {
		return "", err
	}
	return path, nil
}
