package services

import (
	"context"
	"crypto/rand"
	"errors"

	"app/simulator"
	"go.laravel.com/db"
)

var ErrConflict = errors.New("key_conflict")
var ErrLimit = errors.New("limit_below_usage")

type Execution struct {
	ID, Status, Fingerprint, Period, TenantID string
	Price                                     int64
}

func lock(ctx context.Context) string {
	if db.From(ctx).Dialect() == db.Postgres {
		return " FOR UPDATE"
	}
	return ""
}

// Serialize first use of a month and policy changes on the tenant before
// locking the balance. Settlement never needs the tenant lock.
func (s *Services) balance(ctx context.Context, tenant string) (string, int64, error) {
	cap, err := db.SelectOne[int64](ctx, "SELECT coalesce(monthly,0) FROM tenants WHERE id=?"+lock(ctx), tenant)
	if err != nil {
		return "", 0, err
	}
	month := s.Now().UTC().Format("2006-01")
	_, err = db.Exec(ctx, "INSERT INTO balances(tenant_id,period,cap) VALUES(?,?,?) ON CONFLICT DO NOTHING", tenant, month, cap)
	if err != nil {
		return "", 0, err
	}
	free, err := db.SelectOne[int64](ctx, "SELECT cap-spent-held FROM balances WHERE tenant_id=? AND period=?"+lock(ctx), tenant, month)
	return month, free, err
}

func (s *Services) SetLimit(ctx context.Context, tenant string, limit int64, actor string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		month, _, err := s.balance(ctx, tenant)
		if err != nil {
			return err
		}
		previous, err := db.SelectOne[int64](ctx, "SELECT cap FROM balances WHERE tenant_id=? AND period=?", tenant, month)
		if err != nil {
			return err
		}
		used, err := db.SelectOne[int64](ctx, "SELECT held+spent FROM balances WHERE tenant_id=? AND period=?", tenant, month)
		if err != nil {
			return err
		}
		if limit < used {
			return ErrLimit
		}
		if _, err = db.Exec(ctx, "UPDATE tenants SET monthly=? WHERE id=?", limit, tenant); err != nil {
			return err
		}
		if _, err = db.Exec(ctx, "UPDATE balances SET cap=? WHERE tenant_id=? AND period=?", limit, tenant, month); err != nil {
			return err
		}
		if previous == limit {
			return nil
		}
		return audit(ctx, actor, "limit", tenant, formatCents(previous), formatCents(limit))
	})
}

const executionSQL = "SELECT id,status,fingerprint,period,tenant_id,price FROM executions WHERE "

func Read(ctx context.Context, a Agent, id string) (Execution, error) {
	return db.SelectOne[Execution](ctx, executionSQL+"tenant_id=? AND agent_id=? AND id=?", a.TenantID, a.AgentID, id)
}

func record(ctx context.Context, e Execution, event string, held, spent int64) error {
	if _, err := db.Exec(ctx, "UPDATE balances SET held=held+?,spent=spent+? WHERE tenant_id=? AND period=?", held, spent, e.TenantID, e.Period); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "INSERT INTO ledger(execution_id,event,held_delta,spent_delta) VALUES(?,?,?,?)", e.ID, event, held, spent)
	return err
}

func (s *Services) Execute(ctx context.Context, a Admission) (Execution, error) {
	var e Execution
	dispatch := false
	fingerprint := Verifier(Tool + "\x00" + a.ContactID)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		month, free, err := s.balance(ctx, a.TenantID)
		if err != nil {
			return err
		}
		prior, err := db.Select[Execution](ctx, executionSQL+"tenant_id=? AND agent_id=? AND request_key=?", a.TenantID, a.AgentID, a.Key)
		if err != nil {
			return err
		}
		if len(prior) > 0 {
			e = prior[0]
			if e.Fingerprint != fingerprint {
				return ErrConflict
			}
			return nil
		}
		e = Execution{ID: "ex_" + rand.Text(), TenantID: a.TenantID, Period: month, Price: simulator.PriceCents, Fingerprint: fingerprint, Status: "held"}
		if free < e.Price {
			e.Status = "budget_exceeded"
		}
		_, err = db.Exec(ctx, `INSERT INTO executions(id,tenant_id,agent_id,period,request_key,fingerprint,price,status,created_at)
 VALUES(?,?,?,?,?,?,?,?,?)`, e.ID, e.TenantID, a.AgentID, month, a.Key, fingerprint, e.Price, e.Status, s.Now().UTC())
		if err != nil {
			return err
		}
		if e.Status == "budget_exceeded" {
			return record(ctx, e, e.Status, 0, 0)
		}
		dispatch = true
		return record(ctx, e, "reserve", e.Price, 0)
	})
	if err != nil || !dispatch {
		return e, err
	}
	if s.Dispatch == nil {
		return e, nil
	}
	return s.finish(ctx, e)
}

func (s *Services) finish(ctx context.Context, e Execution) (Execution, error) {
	claimed, err := s.beginDispatch(ctx, e.ID)
	if err != nil || !claimed {
		current, readErr := db.SelectOne[Execution](ctx, executionSQL+"id=?", e.ID)
		if readErr != nil {
			return e, nil
		}
		return current, nil
	}
	receipt, err := s.Dispatch(e.ID)
	if err != nil {
		s.releaseClaim(ctx, e.ID)
		return e, nil
	}
	settled, err := Settle(ctx, e.ID, receipt)
	if err != nil {
		s.releaseClaim(ctx, e.ID)
		return e, nil
	} // The committed hold remains the safe answer.
	return settled, nil
}

func (s *Services) beginDispatch(ctx context.Context, id string) (bool, error) {
	now := s.Now().UTC()
	result, err := db.Exec(ctx, `UPDATE executions SET claimed_until=?, dispatch_started_at=coalesce(dispatch_started_at,?)
 WHERE id=? AND status='held' AND (claimed_until IS NULL OR claimed_until<?)`, now.Add(claimLease), now, id, now)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

func (s *Services) releaseClaim(ctx context.Context, id string) {
	_, _ = db.Exec(ctx, "UPDATE executions SET claimed_until=NULL WHERE id=? AND status='held'", id)
}

func Settle(ctx context.Context, id string, r simulator.Receipt) (Execution, error) {
	var e Execution
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		e, err = db.SelectOne[Execution](ctx, executionSQL+"id=?"+lock(ctx), id)
		if err != nil || e.Status != "held" {
			return err
		}
		event := "release"
		switch {
		case r.Status == "succeeded" && int64(r.ChargedCents) == e.Price:
			event = "charge"
		case r.Status == "rejected" && r.ChargedCents == 0:
		default:
			return errors.New("unconfirmed receipt")
		}
		if err = record(ctx, e, event, -e.Price, int64(r.ChargedCents)); err != nil {
			return err
		}
		e.Status = r.Status
		_, err = db.Exec(ctx, "UPDATE executions SET status=?, claimed_until=NULL, lookup_error=NULL WHERE id=?", e.Status, id)
		return err
	})
	return e, err
}

func CheckLedger(ctx context.Context) error {
	mismatches, err := db.SelectOne[int64](ctx, `SELECT count(*) FROM balances b LEFT JOIN
 (SELECT tenant_id,period,sum(held_delta) AS held,sum(spent_delta) AS spent
 FROM executions JOIN ledger ON executions.id=ledger.execution_id GROUP BY tenant_id,period) l
 ON l.tenant_id=b.tenant_id AND l.period=b.period
 WHERE b.held<>coalesce(l.held,0) OR b.spent<>coalesce(l.spent,0)`)
	if err != nil {
		return err
	}
	if mismatches != 0 {
		return errors.New("ledger and balance totals differ")
	}
	return nil
}
