// CORS feature tests prove allowed Nuxt origins, rejected unknown origins, and Flutter calls with no Origin.
package feature_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"app/tests"
)

// TestNuxtOriginCanPreflightRegister proves a localhost Nuxt origin may preflight register.
func TestNuxtOriginCanPreflightRegister(t *testing.T) {
	client := tests.New(t)
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/register", nil)
	request.Header.Set("Origin", "http://localhost:3001")
	request.Header.Set("Access-Control-Request-Method", "POST")
	request.Header.Set("Access-Control-Request-Headers", "content-type,authorization,idempotency-key,accept")

	client.Do(request).
		AssertHeader("Access-Control-Allow-Origin", "http://localhost:3001")
}

// TestUnknownBrowserOriginIsNotAllowed proves an unknown Origin is not echoed back.
func TestUnknownBrowserOriginIsNotAllowed(t *testing.T) {
	client := tests.New(t)
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/register", nil)
	request.Header.Set("Origin", "http://evil.example")
	request.Header.Set("Access-Control-Request-Method", "POST")
	request.Header.Set("Access-Control-Request-Headers", "content-type")

	client.Do(request).AssertHeaderMissing("Access-Control-Allow-Origin")
}

// TestFlutterRequestsWithoutOriginStillReachTheAPI proves native calls with no Origin header still succeed.
func TestFlutterRequestsWithoutOriginStillReachTheAPI(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/version").
		AssertOK().
		AssertHeaderMissing("Access-Control-Allow-Origin")
}
