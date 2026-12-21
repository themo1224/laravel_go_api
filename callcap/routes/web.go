package routes

import (
	"net/http"
	"os"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home)
	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func home(*web.Request) *web.Response {
	admin := os.Getenv("ADMIN_URL")
	if admin == "" {
		admin = "http://127.0.0.1:5173"
	}
	return web.JSON(map[string]string{
		"service": "callcap",
		"admin":   admin,
		"health":  "/up",
	})
}
