// Package wallet returns the signed-in user's NGN balance and paginated
// transaction history.
//
// Flow: GET /api/v1/wallet loads the wallet row and display balance.
// GET /api/v1/transactions lists rows where the caller is initiator or
// counterparty. Both routes require a bearer token.
//
// Constraints: balance reads prefer cached_balance_kobo and fall back to a
// ledger sum. History page size defaults to 15 and is capped at 50. Date
// filters accept YYYY-MM-DD or RFC3339; a date-only "to" includes the whole
// calendar day.
//
// Failure cases: 401 when the bearer token is missing or invalid. Query
// parse errors return 422.
package wallet

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

// Show returns the caller's wallet, display balance in kobo, currency, KYC
// status, and user record. Success is 200. A missing wallet is a server
// error rather than 404, because registration always creates one.
func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	wallet, err := actions.WalletForUser(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	// DisplayBalanceKobo prefers the cached ledger balance when it is set.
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

// HistoryQuery is the query string for GET /api/v1/transactions.
// Type, status, from, to, and q are optional filters. PerPage and Limit
// both control page size; PerPage wins when both are set.
type HistoryQuery struct {
	Type    string `json:"type"`
	Status  string `json:"status"`
	From    string `json:"from"`
	To      string `json:"to"`
	Search  string `json:"q"`
	Limit   int    `json:"limit"`
	PerPage int    `json:"per_page"`
}

// History paginates transactions the caller initiated or received.
// Success is 200 with the framework page envelope. Invalid query binding
// returns 422. Unparseable dates are ignored rather than rejected, so a
// typo in from/to does not fail the whole list.
func History(r *web.Request) *web.Response {
	query, err := r.Query[HistoryQuery]()
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	size := support.PageSize(query.PerPage, query.Limit, 15)

	// Include both sides of a transfer so the recipient also sees the row.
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
			// Date-only "to" is inclusive of that calendar day.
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
