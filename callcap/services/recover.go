package services

import (
	"context"
	"time"

	"app/simulator"
	"go.laravel.com/db"
)

const (
	claimLease     = 30 * time.Second
	staleAfter     = 5 * time.Second
	dedupWindow    = 24 * time.Hour
	reconcileBatch = 20
)

type Hold struct {
	ID                string
	Price             int64
	CreatedAt         time.Time  `db:"created_at"`
	DispatchStartedAt *time.Time `db:"dispatch_started_at"`
	LookupError       *string    `db:"lookup_error"`
	ClaimedUntil      *time.Time `db:"claimed_until"`
}

type ReconcileReport struct {
	Claimed, Settled, Held, LookupFailed int
	OldestHold                           time.Duration
	Outcomes                             []string
}

func skipLocked(ctx context.Context) string {
	if db.From(ctx).Dialect() == db.Postgres {
		return " FOR UPDATE SKIP LOCKED"
	}
	return ""
}

func (s *Services) Reconcile(ctx context.Context) (ReconcileReport, error) {
	var report ReconcileReport
	holds, err := s.claimStale(ctx)
	if err != nil {
		return report, err
	}
	report.Claimed = len(holds)
	for _, hold := range holds {
		outcome, err := s.recover(ctx, hold)
		if err != nil {
			return report, err
		}
		report.Outcomes = append(report.Outcomes, hold.ID+":"+outcome)
		switch outcome {
		case "settled":
			report.Settled++
		case "lookup_failed":
			report.LookupFailed++
			report.Held++
		default:
			report.Held++
		}
	}
	report.OldestHold, err = OldestHoldAge(ctx, s.Now())
	return report, err
}

func (s *Services) claimStale(ctx context.Context) ([]Hold, error) {
	now := s.Now().UTC()
	var holds []Hold
	err := db.Transaction(ctx, func(ctx context.Context) error {
		ids, err := db.Select[string](ctx, `SELECT id FROM executions WHERE status='held' AND (
 (claimed_until IS NOT NULL AND claimed_until<?) OR
 (claimed_until IS NULL AND dispatch_started_at IS NOT NULL) OR
 (claimed_until IS NULL AND dispatch_started_at IS NULL AND created_at<=?)
) ORDER BY created_at LIMIT ?`+skipLocked(ctx), now, now.Add(-staleAfter), reconcileBatch)
		if err != nil {
			return err
		}
		until := now.Add(claimLease)
		for _, id := range ids {
			result, err := db.Exec(ctx, `UPDATE executions SET claimed_until=?, reconciled_at=?
 WHERE id=? AND status='held' AND (claimed_until IS NULL OR claimed_until<?)`, until, now, id, now)
			if err != nil {
				return err
			}
			n, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if n != 1 {
				continue
			}
			hold, err := db.SelectOne[Hold](ctx, `SELECT id,price,created_at,dispatch_started_at,lookup_error,claimed_until FROM executions WHERE id=?`, id)
			if err != nil {
				return err
			}
			holds = append(holds, hold)
		}
		return nil
	})
	return holds, err
}

func (s *Services) recover(ctx context.Context, hold Hold) (string, error) {
	outcome, err := s.resolve(ctx, hold)
	if err != nil {
		return "", err
	}
	if outcome != "settled" {
		s.releaseClaim(ctx, hold.ID)
	}
	return outcome, nil
}

func (s *Services) resolve(ctx context.Context, hold Hold) (string, error) {
	if s.Lookup == nil {
		return s.keep(ctx, hold.ID, "lookup_failed")
	}
	receipt, err := s.Lookup(hold.ID)
	if err == nil {
		return s.settleHold(ctx, hold.ID, receipt)
	}
	if !db.IsNotFound(err) {
		return s.keep(ctx, hold.ID, "lookup_failed")
	}
	if !s.dedupValid(hold) {
		return s.keep(ctx, hold.ID, "dedup_expired")
	}
	if s.Dispatch == nil {
		return s.keep(ctx, hold.ID, "missing_receipt")
	}
	if _, err = db.Exec(ctx, "UPDATE executions SET dispatch_started_at=coalesce(dispatch_started_at,?) WHERE id=? AND status='held'", s.Now().UTC(), hold.ID); err != nil {
		return "", err
	}
	receipt, err = s.Dispatch(hold.ID)
	if err == nil {
		return s.settleHold(ctx, hold.ID, receipt)
	}
	receipt, lookupErr := s.Lookup(hold.ID)
	if lookupErr == nil {
		return s.settleHold(ctx, hold.ID, receipt)
	}
	if !db.IsNotFound(lookupErr) {
		return s.keep(ctx, hold.ID, "lookup_failed")
	}
	return s.keep(ctx, hold.ID, "missing_receipt")
}

func (s *Services) dedupValid(hold Hold) bool {
	if hold.DispatchStartedAt == nil {
		return true
	}
	return s.Now().UTC().Sub(hold.DispatchStartedAt.UTC()) <= dedupWindow
}

func (s *Services) settleHold(ctx context.Context, id string, receipt simulator.Receipt) (string, error) {
	e, err := Settle(ctx, id, receipt)
	if err != nil {
		return s.keep(ctx, id, "lookup_failed")
	}
	if e.Status == "held" {
		return s.keep(ctx, id, "missing_receipt")
	}
	return "settled", nil
}

func (s *Services) keep(ctx context.Context, id, reason string) (string, error) {
	_, err := db.Exec(ctx, "UPDATE executions SET lookup_error=? WHERE id=? AND status='held'", reason, id)
	return reason, err
}

func OldestHoldAge(ctx context.Context, now time.Time) (time.Duration, error) {
	created, err := db.Select[time.Time](ctx, "SELECT created_at FROM executions WHERE status='held' ORDER BY created_at LIMIT 1")
	if err != nil {
		return 0, err
	}
	if len(created) == 0 {
		return 0, nil
	}
	age := now.UTC().Sub(created[0].UTC())
	if age < 0 {
		return 0, nil
	}
	return age, nil
}

func LookupFailures(ctx context.Context) (int64, error) {
	return db.SelectOne[int64](ctx, "SELECT count(*) FROM executions WHERE status='held' AND lookup_error IS NOT NULL")
}

func FormatHoldAge(age time.Duration) string {
	if age <= 0 {
		return "0s"
	}
	return age.Truncate(time.Second).String()
}
