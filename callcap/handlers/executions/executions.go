package executions

import (
	"app/services"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type filters struct {
	Tenant string `json:"tenant"`
	Status string `json:"status"`
	ID     string `json:"id"`
}

func Index(r *web.Request) *web.Response {
	var f filters
	if err := r.QueryInto(&f); err != nil {
		return web.Fail(err)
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
		return web.Fail(err)
	}
	return inertia.Render("Admin/Executions/Index", inertia.Props{
		"executions": page.WithQueryString(),
		"filters":    f,
	})
}

func Show(r *web.Request) *web.Response {
	detail, err := services.ExecutionDetailByID(r, r.PathValue("id"))
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"execution": detail, "receipt": nil, "lookupError": detail.LookupError, "nextAction": nextAction(detail)}
	if detail.Status == "held" {
		lookup := services.From(r).Lookup
		if lookup == nil {
			props["lookupError"] = "lookup_failed"
		} else {
			receipt, lookErr := lookup(detail.ID)
			switch {
			case lookErr == nil:
				props["receipt"] = map[string]any{"status": receipt.Status, "charged_cents": receipt.ChargedCents}
				props["lookupError"] = nil
			case db.IsNotFound(lookErr):
				props["lookupError"] = "missing_receipt"
			default:
				props["lookupError"] = "lookup_failed"
			}
		}
	}
	return inertia.Render("Admin/Executions/Show", props)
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
