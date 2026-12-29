// requireUserNames fills blank firstname/lastname and sets both columns NOT NULL.
package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func requireUserNames(ctx context.Context) error {
	hasFirst, err := schema.HasColumn(ctx, "users", "firstname")
	if err != nil || !hasFirst {
		return err
	}
	// Backfill empty names so the NOT NULL constraint can be applied.
	if _, err := db.Exec(ctx, "UPDATE users SET firstname = 'Wallet' WHERE firstname IS NULL OR firstname = ''"); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "UPDATE users SET lastname = 'Holder' WHERE lastname IS NULL OR lastname = ''"); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "ALTER TABLE users ALTER COLUMN firstname SET NOT NULL"); err != nil {
		return err
	}
	_, err = db.Exec(ctx, "ALTER TABLE users ALTER COLUMN lastname SET NOT NULL")
	return err
}
