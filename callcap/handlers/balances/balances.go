package balances

import (
	"app/handlers/sessions"
	"app/services"
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	op, _ := sessions.Current(r)
	rows, err := services.From(r).Balances(r)
	if err != nil {
		return web.Fail(err)
	}
	changes, err := services.PolicyChanges(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Balances", inertia.Props{
		"balances": rows,
		"changes":  changes,
		"canEdit":  op.Role == "admin",
	})
}

type Limit struct {
	LimitCents *int64 `json:"limit_cents"`
}

func (f *Limit) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.LimitCents, rule.Required, rule.Min(0)))
}

func Update(r *web.Request) *web.Response {
	if denied := sessions.AdminOnly(r); denied != nil {
		return denied
	}
	form, err := r.Validate[Limit]()
	if err != nil {
		return web.Fail(err)
	}
	op, _ := sessions.Current(r)
	err = services.From(r).SetLimit(r, r.PathValue("tenant"), *form.LimitCents, op.ID)
	if errors.Is(err, services.ErrLimit) {
		return web.Invalid("limit_cents", "The limit cannot be below held plus spent funds.")
	}
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Limit updated.")
	return web.Redirect("/admin")
}
