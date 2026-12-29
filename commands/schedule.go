// Schedule expires pending funding every minute and runs reconciliation daily.
package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

// Schedule registers the funding expiry and reconciliation jobs.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(actions.ExpireFundingJob{}).EveryMinute()
	s.Job(actions.RunReconciliationJob{}).Daily()
}
