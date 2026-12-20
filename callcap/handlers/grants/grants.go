package grants

import (
	"app/handlers/sessions"
	"app/services"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	op, _ := sessions.Current(r)
	agents, err := services.Agents(r)
	if err != nil {
		return web.Fail(err)
	}
	changes, err := services.PolicyChanges(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Grants", inertia.Props{
		"agents":  agents,
		"changes": changes,
		"canEdit": op.Role == "admin",
	})
}

type Grant struct {
	AgentID string `json:"agent_id"`
	Tool    string `json:"tool"`
	Granted *bool  `json:"granted"`
}

func (f *Grant) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AgentID, rule.Required),
		rule.Field(&f.Tool, rule.Required, rule.In(services.Tool)),
		rule.Field(&f.Granted, rule.Required),
	)
}

func Update(r *web.Request) *web.Response {
	if denied := sessions.AdminOnly(r); denied != nil {
		return denied
	}
	form, err := r.Validate[Grant]()
	if err != nil {
		return web.Fail(err)
	}
	op, _ := sessions.Current(r)
	if err := services.SetGrant(r, form.AgentID, *form.Granted, op.ID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Grant updated.")
	return web.Redirect("/admin/grants")
}
