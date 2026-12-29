// Package welcome renders the Laravel Go skeleton welcome page.
//
// Flow: this handler is leftover from the framework starter. The public
// JSON root lives on GET / and the wallet API lives under /api/v1. Nothing
// in the NGN ledger routes to this package.
//
// Constraints: the page is an Inertia render, not a JSON API response.
//
// Failure cases: none specific to wallet auth; this is not a protected
// money endpoint.
package welcome

import (
	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Show renders the Welcome Inertia page with the framework version.
// Success is the HTML/Inertia response. This is not part of /api/v1.
func Show(r *web.Request) *web.Response {
	return inertia.Render("Welcome", inertia.Props{"laravelVersion": laravel.Version})
}
