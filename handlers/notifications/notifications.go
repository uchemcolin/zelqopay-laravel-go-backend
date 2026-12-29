// Package notifications lists the signed-in user's in-app inbox.
//
// Flow: GET /api/v1/notifications paginates rows for the bearer-token user,
// newest first. Optional type and status filters narrow the list.
//
// Constraints: page size defaults to 15 and is capped at 50. Delivery
// status can stay failed when mail is not configured; the inbox row is
// still stored.
//
// Failure cases: 401 without a valid token; 422 when query binding fails.
package notifications

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

// ListQuery is the query string for GET /api/v1/notifications.
// Type and Status are optional exact filters. PerPage and Limit control
// page size; PerPage wins when both are set.
type ListQuery struct {
	Type    string `json:"type"`
	Status  string `json:"status"`
	PerPage int    `json:"per_page"`
	Limit   int    `json:"limit"`
}

// Index paginates the caller's notifications. Success is 200 with the
// framework page envelope. The query is always scoped to the authenticated
// user id so one account cannot read another inbox.
func Index(r *web.Request) *web.Response {
	query, err := r.Query[ListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	q := model.Query[models.Notification]().
		WhereEq("user_id", user.ID).
		OrderByDesc("created_at").
		OrderByDesc("id")
	if query.Type != "" {
		q = q.WhereEq("type", query.Type)
	}
	if query.Status != "" {
		q = q.WhereEq("status", query.Status)
	}
	page, err := q.Paginate(r, r.Page(support.PageSize(query.PerPage, query.Limit, 15)))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page)
}
