// API feature tests prove version, auth gates, webhook paths, and CORS preflight on v1.
package feature_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

// TestTheAPIReportsLaravelsVersion proves /api/v1/version reports the framework version and api v1.
func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/version").
		AssertOK().
		AssertJSONPath("laravel", laravel.Version).
		AssertJSONPath("api", "v1")
}

// TestLegacyClientRoutesAreGone proves unversioned /api/version and /api/wallet return 404.
func TestLegacyClientRoutesAreGone(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertNotFound()
	client.GetJSON("/api/wallet").AssertNotFound()
}

// TestV1WalletRequiresAuth proves GET /api/v1/wallet without a token is unauthorized.
func TestV1WalletRequiresAuth(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/v1/wallet").AssertUnauthorized()
}

// TestPaystackWebhookAcceptsLegacyAndV1Paths proves both webhook paths reject a bad signature.
func TestPaystackWebhookAcceptsLegacyAndV1Paths(t *testing.T) {
	client := tests.New(t)
	legacy := []byte(`{"event":"charge.success","data":{"id":"legacy-bad-sig","reference":"missing"}}`)
	v1 := []byte(`{"event":"charge.success","data":{"id":"v1-bad-sig","reference":"missing"}}`)

	client.WithHeader("x-paystack-signature", "nope").PostBody("/api/webhooks/paystack", "application/json", legacy).AssertUnauthorized()
	client.WithHeader("x-paystack-signature", "nope").PostBody("/api/v1/webhooks/paystack", "application/json", v1).AssertUnauthorized()
}

// TestV1RegisterPreflightAllowsNuxtOrigin proves register preflight allows the Nuxt localhost origin.
func TestV1RegisterPreflightAllowsNuxtOrigin(t *testing.T) {
	client := tests.New(t)
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/register", nil)
	request.Header.Set("Origin", "http://localhost:3001")
	request.Header.Set("Access-Control-Request-Method", "POST")
	request.Header.Set("Access-Control-Request-Headers", "content-type,authorization,idempotency-key,accept")

	client.Do(request).
		AssertHeader("Access-Control-Allow-Origin", "http://localhost:3001")
}
