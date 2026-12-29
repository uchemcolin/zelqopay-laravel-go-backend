// Package webhooks ingests Paystack provider events.
//
// Flow: Paystack posts to /api/webhooks/paystack or /api/v1/webhooks/paystack.
// The handler reads the raw body first so HMAC-SHA512 is checked against
// the exact bytes Paystack signed, then hands the payload to ingest.
// Ingest stores the event, rejects a bad signature with 401, and queues
// processing. A replay of the same event id is accepted without crediting
// twice.
//
// Constraints: these routes are unauthenticated. Trust comes from the
// signature, not a bearer token. JSON must not be decoded and re-encoded
// before verification, because that would change the signed bytes.
//
// Failure cases: 401 on an invalid signature; 422 on a body that is not
// JSON. A duplicate event id returns 200 accepted.
package webhooks

import (
	"io"

	"go.laravel.com/web"

	"app/actions"
)

// Paystack reads the raw request body, verifies HMAC against
// Paystack-Signature or x-paystack-signature, and returns 200
// {"status":"accepted"} after ingest. Invalid signatures return 401.
// The raw body is required: HMAC is computed over the exact bytes, not
// over a re-serialized JSON object.
func Paystack(r *web.Request) *web.Response {
	// Read the raw body first. Decoding JSON and encoding it again would
	// change whitespace and break the HMAC check.
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.IngestWebhook(r, raw, r.Header.Get("Paystack-Signature"), r.Header.Get("x-paystack-signature")); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"status": "accepted"})
}
