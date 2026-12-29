// splitUserNames replaces users.name with firstname, middlename, and lastname, then requires first and last.
package migrations

import (
	"context"
	"strings"

	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

type legacyUser struct {
	ID   uuid.UUID
	Name string
}

func splitUserNames(ctx context.Context) error {
	hasName, err := schema.HasColumn(ctx, "users", "name")
	if err != nil {
		return err
	}
	if !hasName {
		return nil
	}

	hasFirst, err := schema.HasColumn(ctx, "users", "firstname")
	if err != nil {
		return err
	}
	if !hasFirst {
		// Add nullable name columns so existing rows can be backfilled before NOT NULL.
		if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
			table.String("firstname").Nullable()
			table.String("middlename").Nullable()
			table.String("lastname").Nullable()
		}); err != nil {
			return err
		}
	}

	rows, err := db.Table("users").Select("id", "name").Get[legacyUser](ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		first, middle, last := splitDisplayName(row.Name)
		values := db.Values{
			"firstname": first,
			"lastname":  last,
		}
		if middle != "" {
			values["middlename"] = middle
		}
		if _, err := db.Table("users").WhereEq("id", row.ID).Update(ctx, values); err != nil {
			return err
		}
	}

	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropColumn("name")
	}); err != nil {
		return err
	}

	// firstname and lastname become required after the backfill.
	_, err = db.Exec(ctx, "ALTER TABLE users ALTER COLUMN firstname SET NOT NULL")
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "ALTER TABLE users ALTER COLUMN lastname SET NOT NULL")
	return err
}

func splitDisplayName(name string) (string, string, string) {
	parts := strings.Fields(strings.TrimSpace(name))
	switch len(parts) {
	case 0:
		return "Wallet", "", "Holder"
	case 1:
		return parts[0], "", parts[0]
	case 2:
		return parts[0], "", parts[1]
	default:
		return parts[0], strings.Join(parts[1:len(parts)-1], " "), parts[len(parts)-1]
	}
}
