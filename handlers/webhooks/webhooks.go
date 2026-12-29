// Paystack webhook reads the raw body first so HMAC is checked against the exact bytes Paystack signed.
package webhooks

import (
	"io"

	"go.laravel.com/web"

	"app/actions"
)

func Paystack(r *web.Request) *web.Response {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.IngestWebhook(r, raw, r.Header.Get("Paystack-Signature"), r.Header.Get("x-paystack-signature")); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"status": "accepted"})
}
