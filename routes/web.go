// Package routes registers HTTP and broadcast routes for the application.
//
// Flow: Web serves the public JSON root and a 404 fallback. Health stays
// on /up. First-party wallet traffic is not mounted here; it lives under
// /api/v1.
//
// Constraints: GET / returns JSON pointers, not an HTML marketing page.
//
// Failure cases: unknown browser paths abort with 404.
package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Web registers the public site routes. GET / returns a JSON pointer to
// health and the versioned API. Unknown paths abort with 404 rather than
// rendering an HTML error page.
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
