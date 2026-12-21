package access

import (
	"crypto/rand"
	"go.laravel.com/config"
	"strings"

	"app/services"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

// DemoLogin creates a disposable admin credential for local UI review.
func DemoLogin(r *web.Request) *web.Response {
	if config.From(r).App.Env != "local" {
		return failure(404, "not_found")
	}
	var input struct {
		Role string `json:"role"`
	}
	if r.Body != nil && !decode(r, &input) {
		return failure(422, "invalid_request")
	}
	if input.Role == "" {
		input.Role = "admin"
	}
	if input.Role != "admin" && input.Role != "reader" {
		return failure(422, "invalid_role")
	}
	token := rand.Text()
	_, err := db.Exec(r, `INSERT INTO operators(id,role,verifier,revoked) VALUES (?,?,?,?)
ON CONFLICT(id) DO UPDATE SET role=excluded.role,verifier=excluded.verifier,revoked=excluded.revoked`,
		input.Role, input.Role, services.Verifier(token), false)
	if err != nil {
		return failure(503, "demo_login_unavailable")
	}
	return web.JSON(map[string]string{"token": token})
}

func Me(r *web.Request) *web.Response {
	if denied := operator(r, false); denied != nil {
		return denied
	}
	op, err := services.OperatorByToken(r, r.BearerToken())
	if err != nil {
		return databaseFailure(err, 401, "invalid_credential")
	}
	return web.JSON(op)
}

func Balances(r *web.Request) *web.Response {
	if denied := operator(r, false); denied != nil {
		return denied
	}
	op, err := services.OperatorByToken(r, r.BearerToken())
	if err != nil {
		return databaseFailure(err, 401, "invalid_credential")
	}
	rows, err := services.From(r).Balances(r)
	if err != nil {
		return failure(503, "access_unavailable")
	}
	changes, err := services.PolicyChanges(r)
	if err != nil {
		return failure(503, "access_unavailable")
	}
	return web.JSON(map[string]any{
		"balances": rows,
		"changes":  changes,
		"can_edit": op.Role == "admin",
	})
}

func Overview(r *web.Request) *web.Response {
	if denied := operator(r, false); denied != nil {
		return denied
	}
	var filters struct {
		Period string `json:"period"`
	}
	if err := r.QueryInto(&filters); err != nil {
		return failure(422, "invalid_request")
	}
	service := services.From(r)
	overview, err := service.Overview(r, strings.TrimSpace(filters.Period))
	if err != nil {
		return failure(422, "invalid_period")
	}
	op, err := services.OperatorByToken(r, r.BearerToken())
	if err != nil {
		return databaseFailure(err, 401, "invalid_credential")
	}
	changes, err := services.PolicyChanges(r)
	if err != nil {
		return failure(503, "access_unavailable")
	}
	if len(changes) > 4 {
		changes = changes[:4]
	}
	currentPeriod := service.Now().UTC().Format("2006-01")
	return web.JSON(map[string]any{
		"period":          overview.Period,
		"periods":         overview.Periods,
		"balances":        overview.Balances,
		"daily_spend":     overview.DailySpend,
		"changes":         changes,
		"can_edit":        op.Role == "admin",
		"can_edit_limits": op.Role == "admin" && overview.Period == currentPeriod,
	})
}

type executionFilters struct {
	Tenant string `json:"tenant"`
	Status string `json:"status"`
	ID     string `json:"id"`
}

func Executions(r *web.Request) *web.Response {
	if denied := operator(r, false); denied != nil {
		return denied
	}
	var f executionFilters
	if err := r.QueryInto(&f); err != nil {
		return failure(422, "invalid_request")
	}
	f.Tenant = strings.TrimSpace(f.Tenant)
	f.Status = strings.TrimSpace(f.Status)
	f.ID = strings.TrimSpace(f.ID)
	if f.Status != "" && !allowedStatus(f.Status) {
		f.Status = ""
	}
	page, err := db.Table("executions").
		Select("id", "tenant_id", "agent_id", "period", "status", "price", "created_at", "lookup_error").
		When(f.Tenant != "", func(q *db.Query) *db.Query { return q.WhereEq("tenant_id", f.Tenant) }).
		When(f.Status != "", func(q *db.Query) *db.Query { return q.WhereEq("status", f.Status) }).
		When(f.ID != "", func(q *db.Query) *db.Query { return q.WhereEq("id", f.ID) }).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate[services.ExecutionRow](r, r.Page(20))
	if err != nil {
		return failure(503, "access_unavailable")
	}
	return web.JSON(page.WithQueryString())
}

func Execution(r *web.Request) *web.Response {
	if denied := operator(r, false); denied != nil {
		return denied
	}
	detail, err := services.ExecutionDetailByID(r, r.PathValue("id"))
	if err != nil {
		return databaseFailure(err, 404, "unknown_execution")
	}
	payload := map[string]any{
		"execution":    detail,
		"receipt":      nil,
		"lookup_error": detail.LookupError,
		"next_action":  nextAction(detail),
	}
	if detail.Status == "held" {
		lookup := services.From(r).Lookup
		if lookup == nil {
			payload["lookup_error"] = "lookup_failed"
		} else {
			receipt, lookErr := lookup(detail.ID)
			switch {
			case lookErr == nil:
				payload["receipt"] = map[string]any{"status": receipt.Status, "charged_cents": receipt.ChargedCents}
				payload["lookup_error"] = nil
			case db.IsNotFound(lookErr):
				payload["lookup_error"] = "missing_receipt"
			default:
				payload["lookup_error"] = "lookup_failed"
			}
		}
	}
	return web.JSON(payload)
}

func allowedStatus(status string) bool {
	switch status {
	case "held", "succeeded", "rejected", "budget_exceeded":
		return true
	default:
		return false
	}
}

func nextAction(detail services.ExecutionDetail) any {
	if detail.Status != "held" {
		return nil
	}
	return "This hold stays in place until a provider receipt proves the outcome. Look up the receipt, then run executions:reconcile. Do not release the hold by age."
}
