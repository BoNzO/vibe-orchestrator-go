package storage

import (
	"context"
	"errors"
)

// CampaignAuthorizedRoot is one immutable slot-to-fixture-root binding written
// by the campaign coordinator before the slot can produce effects.
type CampaignAuthorizedRoot struct {
	CampaignID      string
	RunID           string
	Slot            int
	Root            string
	FixtureIdentity string
	CreatedAt       string
}

// CampaignAuthorizedRoots reads the durable registry rows for one campaign.
// Callers must still validate path and identity binding against the current
// authoritative configuration.
func (db *DB) CampaignAuthorizedRoots(ctx context.Context, campaignID string) ([]CampaignAuthorizedRoot, error) {
	if db == nil || campaignID == "" {
		return nil, errors.New("storage: invalid campaign authorized-root query")
	}
	rows, err := db.QueryContext(ctx, `SELECT campaign_id,run_id,slot,root,fixture_identity,created_at FROM campaign_authorized_roots WHERE campaign_id=? ORDER BY slot`, campaignID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CampaignAuthorizedRoot
	for rows.Next() {
		var r CampaignAuthorizedRoot
		if err := rows.Scan(&r.CampaignID, &r.RunID, &r.Slot, &r.Root, &r.FixtureIdentity, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
