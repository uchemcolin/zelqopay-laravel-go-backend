// Transfer handler requires Idempotency-Key so a retried send cannot debit twice.
package transfers

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

type TransferForm struct {
	Recipient  string `json:"recipient"`
	AmountKobo int64  `json:"amount_kobo"`
}

func (f *TransferForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Recipient, rule.Required),
		rule.Field(&f.AmountKobo, rule.Required, rule.Min(1)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TransferForm]()
	if err != nil {
		return web.Fail(err)
	}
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
