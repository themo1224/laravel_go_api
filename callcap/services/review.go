package services

import (
	"context"
	"sort"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type Balance struct {
	TenantID  string `json:"tenant_id"`
	Period    string `json:"period"`
	Cap       int64  `json:"cap"`
	Held      int64  `json:"held"`
	Spent     int64  `json:"spent"`
	Available int64  `json:"available"`
}

type PolicyChange struct {
	Actor     string    `json:"actor"`
	Kind      string    `json:"kind"`
	Target    string    `json:"target"`
	Previous  string    `json:"previous"`
	Next      string    `json:"next"`
	CreatedAt time.Time `json:"created_at"`
}

type ExecutionRow struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	AgentID     string    `json:"agent_id"`
	Period      string    `json:"period"`
	Status      string    `json:"status"`
	Price       int64     `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	LookupError *string   `json:"lookup_error"`
}

type Movement struct {
	Event      string    `json:"event"`
	HeldDelta  int64     `json:"held_delta"`
	SpentDelta int64     `json:"spent_delta"`
	CreatedAt  time.Time `json:"created_at"`
}

type ExecutionDetail struct {
	ExecutionRow
	Tool   string     `json:"tool"`
	Reason string     `json:"reason"`
	Ledger []Movement `json:"ledger"`
}

func audit(ctx context.Context, actor, kind, target, previous, next string) error {
	if actor == "" {
		return nil
	}
	_, err := db.Exec(ctx, "INSERT INTO policy_changes(actor,kind,target,previous,next,created_at) VALUES(?,?,?,?,?,?)",
		actor, kind, target, previous, next, date.Now(ctx).UTC())
	return err
}

func formatCents(v int64) string {
	return strconv.FormatInt(v, 10)
}

func (s *Services) Balances(ctx context.Context) ([]Balance, error) {
	month := s.Now().UTC().Format("2006-01")
	rows, err := db.Select[Balance](ctx, `SELECT tenant_id, period, cap, held, spent, cap-held-spent AS available
FROM balances ORDER BY tenant_id, period DESC`)
	if err != nil {
		return nil, err
	}
	tenants, err := db.Select[struct {
		ID      string
		Monthly *int64
	}](ctx, "SELECT id, monthly FROM tenants ORDER BY id")
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, row := range rows {
		if row.Period == month {
			have[row.TenantID] = true
		}
	}
	for _, tenant := range tenants {
		if have[tenant.ID] {
			continue
		}
		cap := int64(0)
		if tenant.Monthly != nil {
			cap = *tenant.Monthly
		}
		rows = append(rows, Balance{TenantID: tenant.ID, Period: month, Cap: cap, Available: cap})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].TenantID != rows[j].TenantID {
			return rows[i].TenantID < rows[j].TenantID
		}
		return rows[i].Period > rows[j].Period
	})
	return rows, nil
}

func PolicyChanges(ctx context.Context) ([]PolicyChange, error) {
	return db.Select[PolicyChange](ctx, `SELECT actor, kind, target, previous, next, created_at
FROM policy_changes ORDER BY created_at DESC, id DESC LIMIT 50`)
}

func ExecutionDetailByID(ctx context.Context, id string) (ExecutionDetail, error) {
	row, err := db.SelectOne[ExecutionRow](ctx, `SELECT id, tenant_id, agent_id, period, status, price, created_at, lookup_error
FROM executions WHERE id=?`, id)
	if err != nil {
		return ExecutionDetail{}, err
	}
	ledger, err := db.Select[Movement](ctx, `SELECT event, held_delta, spent_delta, created_at
FROM ledger WHERE execution_id=? ORDER BY CASE event WHEN 'reserve' THEN 0 WHEN 'budget_exceeded' THEN 1 ELSE 2 END, created_at`, id)
	if err != nil {
		return ExecutionDetail{}, err
	}
	return ExecutionDetail{ExecutionRow: row, Tool: Tool, Reason: reason(row.Status), Ledger: ledger}, nil
}

func reason(status string) string {
	switch status {
	case "succeeded":
		return "charged"
	case "rejected":
		return "released"
	case "budget_exceeded":
		return "denied"
	case "held":
		return "awaiting confirmation"
	default:
		return status
	}
}
