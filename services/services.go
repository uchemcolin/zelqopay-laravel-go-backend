// Services holds the Paystack client and app URL used by funding and payouts.
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/paystack"
)

// Services is the request-scoped service bag.
type Services struct {
	Paystack *paystack.Client
	AppURL   string
	Debug    bool
}

// New builds Services from env. An empty Paystack secret, or PAYSTACK_MOCK=true, uses the mock client.
func New(env *config.Env, app *laravel.App) Services {
	secret := env.String("PAYSTACK_SECRET_KEY")
	base := env.String("PAYSTACK_BASE_URL", "https://api.paystack.co")
	appURL := env.String("APP_URL", "http://localhost:8000")
	mock := secret == "" || env.String("PAYSTACK_MOCK") == "true"

	return Services{
		Paystack: &paystack.Client{
			Secret:  secret,
			BaseURL: base,
			Mock:    mock,
			AppURL:  appURL,
		},
		AppURL: appURL,
		Debug:  env.String("APP_DEBUG") == "true",
	}
}

// From returns the Services bag stored on ctx.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
