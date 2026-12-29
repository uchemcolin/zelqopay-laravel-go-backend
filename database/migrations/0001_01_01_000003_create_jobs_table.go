// createJobsTable creates the framework queue tables for notification, webhook, and payout jobs.
package migrations

import (
	"context"

	"go.laravel.com/queue"
)

func createJobsTable(ctx context.Context) error {
	// Framework queue tables. Jobs are dispatched after the business row is committed.
	return queue.CreateTables(ctx)
}
