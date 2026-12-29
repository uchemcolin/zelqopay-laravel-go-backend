// Package bootstrap wires the Laravel Go application: routes, middleware,
// database drivers, migrations, seeders, commands, schedule, listeners,
// jobs, and services.
//
// Flow: main calls Options and laravel.Run. Web, API, and Channels come
// from routes. Health is /up. API traffic on api/* gets CORS and a global
// per-minute throttle; route groups add tighter auth, money, and read
// buckets.
//
// Constraints: CORS is limited to api/* and the configured frontend
// origins. Rate-limit headers Retry-After, X-RateLimit-Limit, and
// X-RateLimit-Remaining are exposed to browsers.
//
// Failure cases: throttle exhaustion returns 429. CORS rejection is
// handled by the framework middleware before handlers run.
package bootstrap

import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support"
)

// Options returns the application configuration passed to laravel.Run.
// It mounts web, API, and channel routes, enables Postgres, and builds
// services (including the Paystack client) per request context.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
			m.Replace(middleware.HandleCORS{
				Paths:          []string{"api/*"},
				AllowedOrigins: support.CORSAllowedOrigins(),
				ExposedHeaders: []string{"Retry-After", "X-RateLimit-Limit", "X-RateLimit-Remaining"},
				MaxAge:         time.Hour,
			})
			// Global API throttle sits above the tighter auth, money, and read buckets.
			m.API.Append(middleware.ThrottlePerMinute(support.RateLimitPerMinute("API_RATE_LIMIT_PER_MINUTE", 120)).WithBucket("api"))
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
