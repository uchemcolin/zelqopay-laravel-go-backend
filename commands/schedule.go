package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(actions.ExpireFundingJob{}).EveryMinute()
	s.Job(actions.RunReconciliationJob{}).Daily()
}
