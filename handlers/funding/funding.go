// Funding handler starts a Paystack or mock checkout. Credit happens later from the signed webhook, not from this request.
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

type FundForm struct {
	AmountKobo int64 `json:"amount_kobo"`
}

func (f *FundForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.AmountKobo, rule.Required, rule.Min(1)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[FundForm]()
	if err != nil {
		return web.Fail(err)
	}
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
	if tx.InitiatorUserID == nil || *tx.InitiatorUserID != user.ID {
		return web.Fail(support.NotFound("funding not found"))
	}
	return web.JSON(tx)
}
