// Tests boot a Laravel test client with a rewritten DATABASE_URL and a refreshed schema.
package tests

import (
	"os"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/support"
)

// New returns a test client. TEST_DATABASE_URL or DATABASE_URL is rewritten for Supabase SSL when needed.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	support.NormalizeDatabaseEnv()
	env := map[string]string{
		"APP_ENV":              "testing",
		"APP_DEBUG":            "true",
		"BCRYPT_ROUNDS":        "4",
		"BROADCAST_CONNECTION": "discard",
		"CACHE_STORE":          "memory",
		"FEATURE_STORE":        "memory",
		"INERTIA_SSR":          "false",
		"FILESYSTEM_DISK":      "local",
		"MAIL_MAILER":          "log",
		"OTEL_SDK_DISABLED":    "true",
		"QUEUE_CONNECTION":     "sync",
		"SEARCH_ENGINE":        "database",
		"SESSION_DRIVER":       "memory",
		"SMS_SENDER":           "log",
		"WORKFLOW_STORE":       "memory",
	}
	if testURL := os.Getenv("TEST_DATABASE_URL"); testURL != "" {
		env["DATABASE_URL"] = support.NormalizeDatabaseURL(testURL)
	} else if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		env["DATABASE_URL"] = support.NormalizeDatabaseURL(dbURL)
	}
	with = append([]laraveltest.Option{
		laraveltest.Env(env),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
