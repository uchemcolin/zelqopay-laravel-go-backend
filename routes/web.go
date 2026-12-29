// Web serves the public JSON root and a 404 fallback. Health stays on /up.
package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.JSON(map[string]string{
			"app":    "ZelqoPay",
			"health": "/up",
			"api":    "/api/v1",
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
