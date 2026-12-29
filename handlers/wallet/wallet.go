// Wallet handlers return the signed-in user balance and paginated history. Balance reads prefer cached_balance_kobo.
package wallet

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	wallet, err := actions.WalletForUser(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	balance, err := actions.DisplayBalanceKobo(r, wallet.LedgerAccountID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"wallet":       wallet,
		"balance_kobo": balance,
		"currency":     models.CurrencyNGN,
		"kyc_status":   user.KYCStatus,
		"user":         user,
	})
}

type HistoryQuery struct {
	Type    string `json:"type"`
	Status  string `json:"status"`
	From    string `json:"from"`
	To      string `json:"to"`
	Search  string `json:"q"`
	Limit   int    `json:"limit"`
	PerPage int    `json:"per_page"`
}

func History(r *web.Request) *web.Response {
	query, err := r.Query[HistoryQuery]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	size := support.PageSize(query.PerPage, query.Limit, 15)

	q := model.Query[models.Transaction]().
		WhereGroup(func(inner *model.Builder[models.Transaction]) *model.Builder[models.Transaction] {
			return inner.WhereEq("initiator_user_id", user.ID).OrWhereEq("counterparty_user_id", user.ID)
		}).
		OrderByDesc("created_at").
		OrderByDesc("id")

	if query.Type != "" {
		q = q.WhereEq("type", query.Type)
	}
	if query.Status != "" {
		q = q.WhereEq("status", query.Status)
	}
	if query.Search != "" {
		q = q.WhereContains("reference", query.Search)
	}
	if query.From != "" {
		if from, err := time.Parse("2006-01-02", query.From); err == nil {
			q = q.WhereGe("created_at", from)
		} else if from, err := time.Parse(time.RFC3339, query.From); err == nil {
			q = q.WhereGe("created_at", from)
		}
	}
	if query.To != "" {
		if to, err := time.Parse("2006-01-02", query.To); err == nil {
			q = q.WhereLe("created_at", to.Add(24*time.Hour-time.Nanosecond))
		} else if to, err := time.Parse(time.RFC3339, query.To); err == nil {
			q = q.WhereLe("created_at", to)
		}
	}

	page, err := q.Paginate(r, r.Page(size))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page)
}
