// RequireAdmin rejects a valid user token with 403. Hiding the Nuxt admin UI is not access control.
package support

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

func TokenUser(r *web.Request, lookup func(*web.Request) (*models.User, error)) (*models.User, error) {
	return lookup(r)
}

func RequireAdmin(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()
	if user == nil || !user.IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}
	return next(r)
}

func FoundUser(user *models.User, err error) (*models.User, error) {
	return auth.Found(user, err)
}
