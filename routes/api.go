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
// First-party clients call /api/v1. /api stays mounted during rollout so the
// live Nuxt Worker can keep working until it is rebuilt. Paystack still posts
// to /api/webhooks/paystack, so that path remains after the client cutover.
func API(route *routing.Router, cfg *config.Config) {
	registerClientRoutes(route)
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
