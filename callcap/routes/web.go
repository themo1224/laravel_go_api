package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/balances"
	"app/handlers/executions"
	"app/handlers/grants"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", sessions.Home)
	route.Get("/login", sessions.Create).Name("login")
	route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("login"))
	route.Post("/logout", sessions.Destroy)

	route.Middleware(sessions.Require{}).Group(func(route *routing.Router) {
		route.Get("/admin", balances.Index)
		route.Put("/admin/tenants/{tenant}/limit", balances.Update)
		route.Get("/admin/grants", grants.Index)
		route.Put("/admin/grants", grants.Update)
		route.Get("/admin/executions", executions.Index)
		route.Get("/admin/executions/{id}", executions.Show)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
