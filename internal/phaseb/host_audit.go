package phaseb

import (
	"context"
	"errors"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
)

// hostAuditJournal is a read-only filesystem view, never a second journal.
// Durable identities remain guest paths; only copies used by host discovery
// are translated. Recovery observations must go through the guest protocol.
type hostAuditJournal struct {
	sqlitejournal.Journal
	mapPath func(string) (string, error)
}

func (j hostAuditJournal) mapIntents(rows []recovery.Intent, err error) ([]recovery.Intent, error) {
	if err != nil {
		return nil, err
	}
	for n := range rows {
		rows[n].Workspace, err = j.mapPath(rows[n].Workspace)
		if err != nil {
			return nil, err
		}
	}
	return rows, nil
}
func (j hostAuditJournal) Pending(ctx context.Context) ([]recovery.Intent, error) {
	return j.mapIntents(j.Journal.Pending(ctx))
}
func (j hostAuditJournal) History(ctx context.Context) ([]recovery.Intent, error) {
	return j.mapIntents(j.Journal.History(ctx))
}
func (j hostAuditJournal) Effects(ctx context.Context, id string) ([]discovery.Effect, error) {
	rows, err := j.Journal.Effects(ctx, id)
	if err != nil {
		return nil, err
	}
	for n := range rows {
		if rows[n].Kind == "output" || rows[n].Kind == "staging" {
			rows[n].Resource, err = j.mapPath(rows[n].Resource)
			if err != nil {
				return nil, err
			}
		}
	}
	return rows, nil
}
func (j hostAuditJournal) ObserveEffect(context.Context, string, string, string, string) error {
	return errors.New("phaseb: host audit requires acknowledged effects; guest recovery required")
}
