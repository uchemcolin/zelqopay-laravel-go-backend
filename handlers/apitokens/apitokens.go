// Package apitokens resolves the Authorization bearer token to a user.
//
// Flow: protected /api/v1 routes call auth.Via(User). The presented token
// is hashed and looked up. last_used_at is written at most every five
// minutes so a busy client does not update the token row on every request.
//
// Constraints: revoked, expired, missing, or inactive-user tokens resolve
// to no user. The raw token is never stored; only the SHA-256 hash is.
//
// Failure cases: a missing or invalid token becomes 401 on routes that
// require authentication. This package itself returns a nil user rather
// than writing the HTTP response.
package apitokens

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// User loads the account for the request bearer token. Success returns the
// active user. A missing, unknown, revoked, or expired token returns a nil
// user so the auth middleware can respond 401. Lookup hashes the presented
// token; the plaintext value is not stored.
func User(r *web.Request) (*models.User, error) {
	user, err := actions.UserFromBearer(r, r.BearerToken())
	if err != nil {
		return nil, err
	}
	return auth.Found(user, nil)
}
