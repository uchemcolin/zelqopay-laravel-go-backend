package feature_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/version").
		AssertOK().
		AssertJSONPath("laravel", laravel.Version).
		AssertJSONPath("api", "v1")
}

func TestLegacyAPIStillServesClientsDuringRollout(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSONPath("app", "ZelqoPay")
	client.GetJSON("/api/wallet").AssertUnauthorized()
}

func TestV1WalletRequiresAuth(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/v1/wallet").AssertUnauthorized()
}

func TestPaystackWebhookAcceptsLegacyAndV1Paths(t *testing.T) {
	client := tests.New(t)
	legacy := []byte(`{"event":"charge.success","data":{"id":"legacy-bad-sig","reference":"missing"}}`)
	v1 := []byte(`{"event":"charge.success","data":{"id":"v1-bad-sig","reference":"missing"}}`)

	client.WithHeader("x-paystack-signature", "nope").PostBody("/api/webhooks/paystack", "application/json", legacy).AssertUnauthorized()
	client.WithHeader("x-paystack-signature", "nope").PostBody("/api/v1/webhooks/paystack", "application/json", v1).AssertUnauthorized()
}

func TestV1RegisterPreflightAllowsNuxtOrigin(t *testing.T) {
	client := tests.New(t)
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/register", nil)
	request.Header.Set("Origin", "http://localhost:3001")
	request.Header.Set("Access-Control-Request-Method", "POST")
	request.Header.Set("Access-Control-Request-Headers", "content-type,authorization,idempotency-key,accept")

	client.Do(request).
		AssertHeader("Access-Control-Allow-Origin", "http://localhost:3001")
}
