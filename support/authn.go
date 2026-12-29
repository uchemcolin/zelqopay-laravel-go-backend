// RequireAdmin rejects a valid user token with 403. Hiding the Nuxt admin UI is not access control.
package support

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// TokenUser resolves the bearer user through the provided lookup.
func TokenUser(r *web.Request, lookup func(*web.Request) (*models.User, error)) (*models.User, error) {
	return lookup(r)
}

// RequireAdmin aborts with 403 unless the request user is an admin.
func RequireAdmin(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()
	if user == nil || !user.IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}
	return next(r)
}

// FoundUser maps a lookup result onto the auth guard's found/not-found contract.
func FoundUser(user *models.User, err error) (*models.User, error) {
	return auth.Found(user, err)
}
