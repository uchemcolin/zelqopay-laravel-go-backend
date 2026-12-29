// Bearer lookup hashes the presented token and loads the user. last_used_at is written at most every five minutes.
package apitokens

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func User(r *web.Request) (*models.User, error) {
	user, err := actions.UserFromBearer(r, r.BearerToken())
	if err != nil {
		return nil, err
	}
	return auth.Found(user, nil)
}
