package podmanruntime

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
)

// RetainedEffect describes an observed, inactive container. It is not proof of
// successful execution, and does not include any untrusted command output.
type RetainedEffect struct {
	IntentID string `json:"intent_id"`
	ID       string `json:"id"`
	Status   string `json:"status"`
	Stage    string `json:"stage"`
}

// WithObservationPaths translates trusted host paths to the paths recorded by
// the runtime. It affects inventory checks only, never launch arguments or
// durable journal identities. The returned inventory retains host paths.
func (l *OfflineLauncher) WithObservationPaths(mapper func(string) (string, error)) *OfflineLauncher {
	l.observationPath = mapper
	return l
}

// ObserveRetained checks the entire dedicated domain, including stopped and
// created containers. Only one container for this intent is supported.
// Caller must exclude all launchers and uncertain in-flight remote requests.
func (l *OfflineLauncher) ObserveRetained(ctx context.Context, i recovery.Intent) ([]RetainedEffect, error) {
	return l.ObserveRetainedAll(ctx, []recovery.Intent{i})
}

// ObserveRetainedAll inventories the complete dedicated domain, including
// inactive containers from settled intents. Unknown ownership blocks recovery.
func (l *OfflineLauncher) ObserveRetainedAll(ctx context.Context, history []recovery.Intent) ([]RetainedEffect, error) {
	known := make(map[string]recovery.Intent, len(history))
	for _, i := range history {
		if i.ID == "" || known[i.ID].ID != "" {
			return nil, errors.New("effect inventory: duplicate intent history")
		}
		known[i.ID] = i
	}
	if err := l.runtime.requireRootless(ctx); err != nil {
		return nil, err
	}
	raw, err := l.runtime.command(ctx, "ps", "--all", "--quiet", "--no-trunc", "--sync")
	if err != nil {
		return nil, err
	}
	ids := strings.Fields(string(raw))
	effects := make([]RetainedEffect, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		c, err := l.runtime.inspect(ctx, id)
		if err != nil {
			return nil, err
		}
		w, err := c.worker()
		i := known[w.IntentID]
		stage := l.StagePath(i.ID)
		runtimeStage, runtimeWorkspace := stage, i.Workspace
		if l.observationPath != nil {
			var mapErr error
			runtimeStage, mapErr = l.observationPath(stage)
			if mapErr != nil {
				return nil, mapErr
			}
			runtimeWorkspace, mapErr = l.observationPath(i.Workspace)
			if mapErr != nil {
				return nil, mapErr
			}
		}
		workspaceOK := w.Workspace == runtimeWorkspace || l.labelMatches(runtimeWorkspace, w.Workspace)
		if err != nil || (i.Phase != "authorized" && i.Phase != "settled") || w.IntentID != i.ID || w.RunID != i.RunID || !workspaceOK || !l.labelMatches(runtimeStage, c.Config.Labels["io.vibe.stage"]) || seen[i.ID] {
			return nil, fmt.Errorf("effect inventory: unknown container id=%s intent=%q known=%q run=%q/%q workspace=%q wantWs=%q wsOK=%v stage=%q wantStage=%q phase=%q err=%v", id, w.IntentID, i.ID, w.RunID, i.RunID, w.Workspace, runtimeWorkspace, workspaceOK, c.Config.Labels["io.vibe.stage"], runtimeStage, i.Phase, err)
		}
		seen[i.ID] = true
		active, err := c.active()
		if err != nil || active {
			return nil, errors.New("effect inventory: writer not quiescent")
		}
		network := ""
		if l.m2 != nil {
			network, _ = m2Names(i.ID)
		}
		// Retained containers are attested with the profile that created them:
		// read-only roles bind the stage read-only, the worker binds it writable.
		role := ""
		if c.Config != nil {
			role = c.Config.Labels["io.vibe.role"]
		}
		if err := l.verifySandboxMode(ctx, id, runtimeStage, runtimeStage, network, role == "", role); err != nil {
			return nil, err
		}
		effects = append(effects, RetainedEffect{IntentID: i.ID, ID: id, Status: c.State.Status, Stage: stage})
	}
	slices.SortFunc(effects, func(a, b RetainedEffect) int { return strings.Compare(a.IntentID, b.IntentID) })
	return effects, nil
}
