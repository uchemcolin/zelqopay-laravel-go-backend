// Package routes registers HTTP and broadcast routes for the application.
//
// Flow: Channels is unused for the wallet. Broadcast auth is not part of
// the NGN ledger API. The example private channel remains from the
// framework skeleton and always authorizes.
//
// Constraints: no wallet event is published on these channels.
//
// Failure cases: none for the JSON API; channel auth is not consulted by
// /api/v1 handlers.
package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

// Channels registers broadcast authorization callbacks. The wallet API
// does not use private channels. The example-channel callback currently
// returns true for any signed-in user.
func Channels(channel *routing.Channels) {
	channel.Private("example-channel", func(_ *web.Request, _ *models.User) (bool, error) {
		return true, nil
	})
}
