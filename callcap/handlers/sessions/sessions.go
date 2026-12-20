package sessions

import (
	"app/services"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const sessionKey = "operator_id"

type Require struct{}

func Current(r *web.Request) (services.Operator, bool) {
	id, ok := r.Session().Value[string](sessionKey)
	if !ok || id == "" {
		return services.Operator{}, false
	}
	op, err := services.OperatorByID(r, id)
	if err != nil {
		return services.Operator{}, false
	}
	return op, true
}

func (Require) Handle(r *web.Request, next web.Next) *web.Response {
	if _, ok := Current(r); !ok {
		r.Session().Forget(sessionKey)
		return web.Redirect("/login")
	}
	return next(r)
}

func Home(r *web.Request) *web.Response {
	if _, ok := Current(r); ok {
		return web.Redirect("/admin")
	}
	return web.Redirect("/login")
}

func Create(r *web.Request) *web.Response {
	if _, ok := Current(r); ok {
		return web.Redirect("/admin")
	}
	return inertia.Render("Auth/Login", inertia.Props{})
}

type Login struct {
	Token string `json:"token"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	op, err := services.OperatorByToken(r, strings.TrimSpace(form.Token))
	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid("token", "That operator token is not valid.")
		}
		return web.Fail(err)
	}
	r.Session().Regenerate()
	r.Session().Put(sessionKey, op.ID)
	return web.Redirect("/admin")
}

func Destroy(r *web.Request) *web.Response {
	r.Session().Invalidate()
	return web.Redirect("/login").WithStatus(http.StatusSeeOther)
}

func AdminOnly(r *web.Request) *web.Response {
	op, ok := Current(r)
	if !ok {
		return web.Redirect("/login")
	}
	if op.Role != "admin" {
		return web.Abortf(http.StatusForbidden, "Readers cannot change policy.")
	}
	return nil
}
