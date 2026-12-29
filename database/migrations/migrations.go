// Migrations lists forward-only schema changes in apply order.
package migrations

import "go.laravel.com/db"

// All is the ordered migration list. Each name matches the source file.
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000004_create_zelqo_tables", Run: createZelqoTables},
	{Name: "2026_12_23_000005_split_user_names", Run: splitUserNames},
	{Name: "2026_12_23_000006_require_user_names", Run: requireUserNames},
	{Name: "2026_12_23_000007_add_production_indexes", Run: addProductionIndexes},
}
