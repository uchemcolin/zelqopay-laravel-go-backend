// Welcome tests prove the root endpoint names the app.
package feature_test

import (
	"testing"

	"app/tests"
)

// TestTheRootEndpointNamesTheApp proves GET / returns the ZelqoPay app name.
func TestTheRootEndpointNamesTheApp(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertJSONPath("app", "ZelqoPay")
}
