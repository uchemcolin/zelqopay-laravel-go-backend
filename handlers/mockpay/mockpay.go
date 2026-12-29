// Package mockpay stands in for Paystack checkout when mock mode is enabled.
//
// Flow: GET /api/v1/mock/checkout/{reference} renders a local pay page for
// a pending funding row. POST /api/v1/mock/checkout/{reference}/pay builds
// a charge.success payload, signs it with the same HMAC used for live
// webhooks, and feeds it into the same ingest path. Wallet credit still
// happens in webhook processing, not in this handler.
//
// Constraints: these routes are unauthenticated, matching a hosted
// checkout page. The reference must match provider_reference on a funding
// transaction.
//
// Failure cases: 404 when the reference is unknown. Ingest failures
// (including a bad mock signature) surface from the shared webhook path.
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

// Checkout renders the mock Paystack page for a funding reference.
// Success is 200 HTML. An unknown provider_reference returns 404.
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

// Pay marks a mock checkout as paid by posting a signed charge.success
// into the same ingest path used by live Paystack webhooks. Success is
// 200 HTML. An unknown reference returns 404. Credit is applied later by
// the provider-event job, so a replay still credits once.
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
	// Sign the exact JSON bytes that ingest will HMAC-check.
	sig := paystack.SignMock(secret, raw)

	req, _ := http.NewRequest(http.MethodPost, services.From(r).AppURL+"/api/webhooks/paystack", nil)
	_ = req

	// Call ingest in-process with the legacy signature header so mock pay
	// exercises the same verification and idempotent event store as Paystack.
	if err := actions.IngestWebhook(r, raw, "", sig); err != nil {
		return web.Fail(err)
	}

	return web.HTML(`<!doctype html><html><body style="font-family:sans-serif;background:#05070A;color:#F4F7F5;padding:40px"><h1>Payment successful</h1><p>You can return to ZelqoPay.</p></body></html>`)
}
