package routes

import (
	"app/handlers/access"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/v1/executions", access.Store)
	route.Get("/v1/executions/{id}", access.Show)
	route.Put("/v1/admin/tenants/{tenant}/limit", access.Limit)
	route.Get("/v1/admin/grants", access.Index)
	route.Put("/v1/admin/grants", access.Update)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
