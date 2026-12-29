// Mock checkout stands in for Paystack when PAYSTACK_SECRET_KEY is empty. Pay posts a signed charge.success into the same webhook ingest path.
package mockpay

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/paystack"
	"app/services"
	"app/support"
)

func Checkout(r *web.Request) *web.Response {
	ref := r.PathValue("reference")
	tx, err := model.Query[models.Transaction]().WhereEq("provider_reference", ref).First(r)
	if err != nil {
		return web.Fail(support.NotFound("funding not found"))
	}

	html := fmt.Sprintf(`<!doctype html>
<html><head><meta charset="utf-8"><title>ZelqoPay mock checkout</title>
<style>body{font-family:sans-serif;background:#05070A;color:#F4F7F5;display:flex;min-height:100vh;align-items:center;justify-content:center}
.card{background:#081834;padding:32px;border-radius:20px;width:360px}button{background:#04AC4C;color:white;border:0;padding:12px 18px;border-radius:12px;width:100%%;font-size:16px}</style>
</head><body><div class="card"><h1>Mock Paystack</h1><p>Amount: ₦%.2f</p><p>Reference: %s</p>
<form method="post" action="/api/v1/mock/checkout/%s/pay"><button type="submit">Pay now</button></form></div></body></html>`,
		float64(tx.AmountKobo)/100, tx.Reference, ref)

	return web.HTML(html)
}

func Pay(r *web.Request) *web.Response {
	ref := r.PathValue("reference")
	tx, err := model.Query[models.Transaction]().WhereEq("provider_reference", ref).First(r)
	if err != nil {
		return web.Fail(support.NotFound("funding not found"))
	}

	payload := map[string]any{
		"event": "charge.success",
		"data": map[string]any{
			"id":        tx.ID.String(),
			"reference": ref,
			"amount":    tx.AmountKobo,
			"status":    "success",
		},
	}
	raw, _ := json.Marshal(payload)
	secret := services.From(r).Paystack.Secret
	sig := paystack.SignMock(secret, raw)

	req, _ := http.NewRequest(http.MethodPost, services.From(r).AppURL+"/api/webhooks/paystack", nil)
	_ = req

	if err := actions.IngestWebhook(r, raw, "", sig); err != nil {
		return web.Fail(err)
	}

	return web.HTML(`<!doctype html><html><body style="font-family:sans-serif;background:#05070A;color:#F4F7F5;padding:40px"><h1>Payment successful</h1><p>You can return to ZelqoPay.</p></body></html>`)
}
