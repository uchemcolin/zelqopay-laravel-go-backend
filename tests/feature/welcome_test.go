package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheRootEndpointNamesTheApp(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertJSONPath("app", "ZelqoPay")
}
