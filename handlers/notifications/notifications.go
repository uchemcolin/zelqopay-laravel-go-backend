// Notification inbox is paginated. Delivery status can stay failed when mail is not configured.
package notifications

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

type ListQuery struct {
	Type    string `json:"type"`
	Status  string `json:"status"`
	PerPage int    `json:"per_page"`
	Limit   int    `json:"limit"`
}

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
