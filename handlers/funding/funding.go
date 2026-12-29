// Package funding starts a Paystack or mock checkout for an NGN wallet top-up.
//
// Flow: POST /api/v1/funding creates a pending transaction and returns an
// authorization URL. Credit happens later from the signed webhook, not from
// this request. GET /api/v1/funding/{funding} returns one of the caller's
// funding transactions.
//
// Constraints: Idempotency-Key is required on create. Unverified users
// cannot fund above the unverified limit. When PAYSTACK_SECRET_KEY is empty
// the checkout URL points at /api/v1/mock/checkout/{reference}.
//
// Failure cases: 401 without a valid token; 422 when the key or amount is
// missing; 403 when an unverified user exceeds the funding cap; 404 when
// the funding id is unknown or belongs to another user.
package funding

import (
	"uuid"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

// FundForm is the JSON body for POST /api/v1/funding. AmountKobo is the
// top-up amount in kobo.
type FundForm struct {
	AmountKobo int64 `json:"amount_kobo"`
}

// Rules requires a positive amount_kobo.
func (f *FundForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.AmountKobo, rule.Required, rule.Min(1)))
}

// Store initiates funding and returns 201 with the pending transaction and
// authorization URL. Replaying the same Idempotency-Key returns the original
// checkout. Missing Idempotency-Key returns 422. Wallet credit is not
// applied here; the Paystack webhook (or mock checkout) does that later.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[FundForm]()
	if err != nil {
		return web.Fail(err)
	}
	// Idempotency-Key is required so a retried initialize cannot open two checkouts.
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		return web.Fail(support.Unprocessable("Idempotency-Key header is required"))
	}

	result, err := actions.InitiateFunding(r, *r.User[models.User](), form.AmountKobo, key)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(result)
}

// Show returns one funding transaction owned by the caller. An unparseable
// id, a missing row, or a row initiated by someone else all return 404 so
// the endpoint does not leak another user's funding.
func Show(r *web.Request) *web.Response {
	id, err := uuid.Parse(r.PathValue("funding"))
	if err != nil {
		return web.Fail(support.NotFound("funding not found"))
	}
	tx, err := model.Find[models.Transaction](r, id)
	if err != nil {
		return web.Fail(err)
	}
	user := r.User[models.User]()
	// Treat another user's funding as not found rather than 403.
	if tx.InitiatorUserID == nil || *tx.InitiatorUserID != user.ID {
		return web.Fail(support.NotFound("funding not found"))
	}
	return web.JSON(tx)
}
