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
)

// ProductVerifier is the production host-side verifier for authority effects
// and settlement evidence. It reads the same authoritative journal and the
// trusted evidence store; it never accepts a guest-provided hash as proof.
type ProductVerifier struct {
	db       *storage.DB
	resolver *resolver.Resolver
	roots    []string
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
	}, 1000, 8<<20)
	if err != nil {
		return nil, err
	}
	return &ProductVerifier{db: db, resolver: r, roots: roots}, nil
}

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
	found := false
	for _, effect := range effects {
		if effect.Kind == kind && effect.Resource == resource && effect.State == "expected" {
			found = true
			break
		}
	}
	if !found {
		return errors.New("offline product verifier: unbound expected effect")
	}
	switch kind {
	case "output":
		if err := v.safeArtifact(resource, false); err != nil {
			return err
		}
		raw, err := os.ReadFile(resource)
		if err != nil {
			return fmt.Errorf("offline product verifier: output artifact: %w", err)
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != identity {
			return errors.New("offline product verifier: output hash mismatch")
		}
	case "staging":
		if err := v.safeArtifact(resource, true); err != nil {
			return err
		}
		info, err := os.Stat(resource)
		if err != nil || !info.IsDir() {
			return errors.New("offline product verifier: staging artifact missing")
		}
		if identity != intent.CheckpointCommit {
			return errors.New("offline product verifier: staging identity mismatch")
		}
	case "candidate":
		commit, err := gitOutput(ctx, intent.Workspace, "rev-parse", "--verify", resource)
		if err != nil || strings.TrimSpace(commit) != identity {
			return errors.New("offline product verifier: candidate ref mismatch")
		}
		if _, err := gitOutput(ctx, intent.Workspace, "cat-file", "-t", identity); err != nil {
			return errors.New("offline product verifier: candidate commit missing")
		}
	case "container", "runtime":
		if len(identity) != 64 {
			return errors.New("offline product verifier: runtime identity is not immutable")
		}
		if _, err := hex.DecodeString(identity); err != nil {
			return errors.New("offline product verifier: runtime identity is not hexadecimal")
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
