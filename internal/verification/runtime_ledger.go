package verification

import (
	"context"
	"fmt"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// RuntimeLedger binds verification container effects to their host admission.
// This is an adapter on the authoritative DB, not an execution intent or a
// second journal. Expectations and observations are one-shot operations.
type RuntimeLedger struct{ DB *storage.DB }

func (l RuntimeLedger) ExpectEffect(ctx context.Context, admission, kind, resource, image string) error {
	if l.DB == nil || kind != "runtime" || !strings.HasPrefix(resource, "verify:vibe-verify-") || !pinnedImage.MatchString(image) {
		return fmt.Errorf("verification: invalid expected runtime")
	}
	return l.DB.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		a, err := admissionConn(ctx, c, admission)
		if err != nil {
			return err
		}
		if a.State != "admitted" || a.RuntimeIdentity != "podman:"+image {
			return fmt.Errorf("verification: runtime not bound to active admission")
		}
		if err := quarantinedConn(ctx, c, a.RunID); err != nil {
			return err
		}
		_, err = c.ExecContext(ctx, `INSERT INTO verification_runtime_effects(admission_id,resource,image,state,revision,created_at,updated_at) VALUES(?,?,?,'expected',1,?,?)`, admission, resource, image, now(l.DB), now(l.DB))
		return err
	})
}

func (l RuntimeLedger) ObserveEffect(ctx context.Context, admission, kind, resource, identity string) error {
	if l.DB == nil || kind != "runtime" || !containerID.MatchString(identity) {
		return fmt.Errorf("verification: invalid runtime observation")
	}
	return l.DB.Transact(ctx, func(ctx context.Context, c storage.Conn) error {
		a, err := admissionConn(ctx, c, admission)
		if err != nil {
			return err
		}
		if a.State != "admitted" {
			return fmt.Errorf("verification: admission already consumed")
		}
		result, err := c.ExecContext(ctx, `UPDATE verification_runtime_effects SET identity=?,state='observed',revision=2,updated_at=? WHERE admission_id=? AND resource=? AND state='expected' AND revision=1 AND image=?`, identity, now(l.DB), admission, resource, strings.TrimPrefix(a.RuntimeIdentity, "podman:"))
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil || n != 1 {
			return fmt.Errorf("verification: runtime observation conflict")
		}
		return nil
	})
}

func (l RuntimeLedger) QuarantineEffect(ctx context.Context, admission, code string) error {
	if l.DB == nil {
		return fmt.Errorf("verification: ledger unavailable")
	}
	if _, err := admissionConn(ctx, l.DB, admission); err != nil {
		return err
	}
	if _, err := l.DB.ExecContext(ctx, `UPDATE verification_runtime_effects SET state='uncertain',revision=revision+1,updated_at=? WHERE admission_id=? AND state<>'uncertain'`, now(l.DB), admission); err != nil {
		return err
	}
	_, err := l.DB.QuarantineDomain(ctx, "verification_"+admission, code)
	return err
}

func pendingRuntimeEffects(ctx context.Context, c storage.Conn) error {
	var count int
	if err := c.QueryRowContext(ctx, `SELECT count(*) FROM verification_runtime_effects WHERE state<>'observed'`).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return ErrQuarantined
	}
	return nil
}

// The runtime identity in a Podman admission requires exactly one observed
// container per applicable check. A scope with no checks has no runtime effects.
// Fake runtime identities used in hermetic tests have no OCI ledger.
func verifyRuntimeEffects(ctx context.Context, c storage.Conn, a Admission, checks int) error {
	if !strings.HasPrefix(a.RuntimeIdentity, "podman:") {
		return nil
	}
	var total, observed int
	if err := c.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(CASE WHEN state='observed' AND image=? AND length(identity)=64 THEN 1 ELSE 0 END),0) FROM verification_runtime_effects WHERE admission_id=?`, strings.TrimPrefix(a.RuntimeIdentity, "podman:"), a.ID).Scan(&total, &observed); err != nil {
		return err
	}
	if checks < 0 || total != checks || observed != checks {
		return fmt.Errorf("verification: missing observed check runtimes")
	}
	return nil
}
