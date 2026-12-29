// Package main is the process entrypoint for the ZelqoPay HTTP server.
//
// Flow: NormalizeDatabaseEnv rewrites DATABASE_URL before Laravel boots so
// Supabase-style URLs work, then laravel.Run starts the app from
// bootstrap.Options. First-party API traffic is served under /api/v1.
// Paystack webhooks stay on /api/webhooks/paystack and
// /api/v1/webhooks/paystack.
//
// Constraints: database URL normalization must run before the framework
// reads env. Console commands are dispatched by laravel.Run when argv is
// present.
//
// Failure cases: a bad database URL fails at boot rather than on the first
// request.
package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
	"app/support"
)

// main normalizes DATABASE_URL and starts the Laravel Go process.
func main() {
	// Rewrite postgres URLs before Laravel reads DATABASE_URL.
	support.NormalizeDatabaseEnv()
	laravel.Run(bootstrap.Options())
}
