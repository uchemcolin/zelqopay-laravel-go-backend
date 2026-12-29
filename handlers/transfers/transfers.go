// Package transfers moves NGN between two ZelqoPay wallets.
//
// Flow: POST /api/v1/transfers requires a bearer token, a money-rate
// throttle, and an Idempotency-Key header. The action looks up an existing
// key before locking wallets, so a retried send returns the original
// transaction instead of debiting twice.
//
// Constraints: amount is in kobo and must be positive. Recipient is an
// email or phone. Self-transfers are rejected. The sender must have enough
// available balance.
//
// Failure cases: 401 without a valid token; 422 when Idempotency-Key is
// missing, the recipient is unknown, the amount exceeds the transfer limit,
// or funds are insufficient.
package transfers

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

// TransferForm is the JSON body for POST /api/v1/transfers.
// Recipient is the other user's email or phone. AmountKobo is the NGN
// amount in kobo.
type TransferForm struct {
	Recipient  string `json:"recipient"`
	AmountKobo int64  `json:"amount_kobo"`
}

// Rules requires recipient and a positive amount_kobo.
func (f *TransferForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Recipient, rule.Required),
		rule.Field(&f.AmountKobo, rule.Required, rule.Min(1)),
	)
}

// Store posts a wallet-to-wallet transfer and returns 201 with the
// transaction. Replaying the same Idempotency-Key for the same sender
// returns the original row. Missing Idempotency-Key returns 422.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TransferForm]()
	if err != nil {
		return web.Fail(err)
	}
	// Idempotency-Key is required so a client retry cannot debit twice.
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		return web.Fail(support.Unprocessable("Idempotency-Key header is required"))
	}

	tx, err := actions.Transfer(r, *r.User[models.User](), form.Recipient, key, form.AmountKobo)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(tx)
}
