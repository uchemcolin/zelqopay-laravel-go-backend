// createCacheTable creates the framework cache tables used by the database cache store.
package migrations

import (
	"context"

	"go.laravel.com/cache"
)

func createCacheTable(ctx context.Context) error {
	// Framework cache tables. Rate limits and other cache keys live here when CACHE_STORE=database.
	return cache.CreateTables(ctx)
}
