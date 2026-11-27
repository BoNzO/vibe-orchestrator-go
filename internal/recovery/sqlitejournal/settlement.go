package sqlitejournal

import (
	"context"
	"errors"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/enginebridge"
)

var _ enginebridge.Journal = Journal{}

// ReadSettlement reads a receipt from the same migrated journal. It rejects
// pending entries; only the trusted resolver establishes evidence validity.
func (j Journal) ReadSettlement(ctx context.Context, id string) (enginebridge.Settlement, error) {
	i, err := j.DB.GetExecutionIntent(ctx, id)
	if err != nil {
		return enginebridge.Settlement{}, err
	}
	if i.Phase != "settled" || i.Evidence == "" {
		return enginebridge.Settlement{}, errors.New("sqlite journal: intent not settled")
	}
	return enginebridge.Settlement{
		Intent:  recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: i.Phase, Revision: i.Revision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit},
		Outcome: i.Outcome, Evidence: i.Evidence,
	}, nil
}
