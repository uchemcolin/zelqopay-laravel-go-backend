// createSessionsTable creates the framework sessions table with user and last-activity indexes.
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSessionsTable(ctx context.Context) error {
	// sessions stores server-side session payloads. user_id and last_activity are indexed for cleanup.
	return schema.Create(ctx, "sessions", func(table *schema.Blueprint) {
		table.String("id").Primary()
		table.UUID("user_id").Nullable().Index()
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.LongText("payload")
		table.Timestamp("last_activity").Index()
	})
}
