// Package routes registers HTTP and broadcast routes for the application.
//
// Flow: API mounts JSON endpoints under Laravel Go's /api prefix.
// First-party clients call /api/v1. Paystack still posts to
// /api/webhooks/paystack, so that unversioned webhook path stays mounted
// alongside /api/v1/webhooks/paystack. Auth, money, and read routes use
// separate throttle buckets. Admin routes require a bearer token and
// RequireAdmin.
//
// Constraints: webhook and mock checkout routes are unauthenticated.
// Protected reads and writes resolve the user from the bearer token.
//
// Failure cases: missing tokens return 401; a valid non-admin token on
// /api/v1/admin returns 403; throttle exhaustion returns 429.
package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/apitokens"
	authhandlers "app/handlers/auth"
	"app/handlers/funding"
	"app/handlers/kyc"
	"app/handlers/mockpay"
	"app/handlers/notifications"
	"app/handlers/transfers"
	"app/handlers/wallet"
	"app/handlers/webhooks"
	"app/handlers/withdrawals"
	"app/support"
)

// API registers JSON routes under Laravel Go's /api prefix.
// First-party clients call /api/v1. Paystack still posts to
// /api/webhooks/paystack, so that unversioned webhook path stays mounted.
// The versioned webhook at /api/v1/webhooks/paystack is registered with
// the rest of the client routes.
func API(route *routing.Router, cfg *config.Config) {
	// Keep the unversioned Paystack callback. Live dashboards still target it.
	route.Post("/webhooks/paystack", webhooks.Paystack)
	registerClientRoutes(route.Prefix("/v1"))
}

func registerClientRoutes(route *routing.Router) {
	route.Get("/version", version)

	authLimit := middleware.ThrottlePerMinute(support.RateLimitPerMinute("AUTH_RATE_LIMIT_PER_MINUTE", 10)).WithBucket("auth")
	moneyLimit := middleware.ThrottlePerMinute(support.RateLimitPerMinute("MONEY_RATE_LIMIT_PER_MINUTE", 20)).WithBucket("money")
	readLimit := middleware.ThrottlePerMinute(support.RateLimitPerMinute("READ_RATE_LIMIT_PER_MINUTE", 60)).WithBucket("reads")

	route.Post("/auth/register", authhandlers.Register).Middleware(authLimit)
	route.Post("/auth/login", authhandlers.Login).Middleware(authLimit)
	route.Post("/auth/otp/request", authhandlers.RequestOTP).Middleware(authLimit)
	route.Post("/auth/otp/verify", authhandlers.VerifyOTP).Middleware(authLimit)

	// Versioned webhook alias. Signature check is the only auth on this path.
	route.Post("/webhooks/paystack", webhooks.Paystack)
	route.Get("/mock/checkout/{reference}", mockpay.Checkout)
	route.Post("/mock/checkout/{reference}/pay", mockpay.Pay)

	authed := route.Middleware(auth.Via(apitokens.User), readLimit)
	authed.Get("/me", authhandlers.Me)
	authed.Get("/wallet", wallet.Show)
	authed.Get("/transactions", wallet.History)
	authed.Get("/funding/{funding}", funding.Show)
	authed.Get("/notifications", notifications.Index)
	authed.Get("/kyc", kyc.Show)
	authed.Get("/kyc/document", kyc.SignedURL)
	authed.Get("/bank-accounts", withdrawals.Banks)

	money := route.Middleware(auth.Via(apitokens.User), moneyLimit)
	money.Post("/transfers", transfers.Store)
	money.Post("/funding", funding.Store)
	money.Post("/withdrawals", withdrawals.Store)
	money.Post("/bank-accounts", withdrawals.StoreBank)
	money.Post("/kyc", kyc.Store)

	// RequireAdmin returns 403 for a valid non-admin token. A missing token
	// is still 401 from auth.Via before this middleware runs.
	adminRoutes := route.Prefix("/admin").Middleware(auth.Via(apitokens.User), web.MiddlewareFunc(support.RequireAdmin), readLimit)
	adminRoutes.Get("/users", admin.Users)
	adminRoutes.Get("/transactions", admin.Transactions)
	adminRoutes.Get("/transactions/{transaction}", admin.ShowTransaction)
	adminRoutes.Post("/transactions/{transaction}/reverse", admin.Reverse)
	adminRoutes.Post("/transactions/{transaction}/retry", admin.Retry)
	adminRoutes.Get("/kyc", admin.KYCIndex)
	adminRoutes.Post("/kyc/{submission}/review", admin.ReviewKYC)
	adminRoutes.Get("/audit-logs", admin.AuditLogs)
	adminRoutes.Post("/settlements", admin.IngestSettlement)
	adminRoutes.Post("/reconciliation", admin.Reconcile)
	adminRoutes.Get("/reconciliation", admin.ReconciliationRuns)
	adminRoutes.Get("/reconciliation/{run}/discrepancies", admin.Discrepancies)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version, "app": "ZelqoPay", "api": "v1"})
}
