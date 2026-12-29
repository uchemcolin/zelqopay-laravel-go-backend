// createUsersTable creates users with unique email/phone and indexes for KYC and role lookups.
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	// users holds login identity. Email and phone are unique when present.
	// Password is a hash. Indexes on kyc_status and role support admin filters.
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("firstname")
		table.String("middlename").Nullable()
		table.String("lastname")
		table.String("email").Nullable().Unique()
		table.String("phone").Nullable().Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.String("role").Default("user")
		table.String("kyc_status").Default("unverified")
		table.String("status").Default("active")
		table.Timestamps()

		table.Index("kyc_status")
		table.Index("role")
	})
}
