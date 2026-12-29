// Queued jobs credit provider events, deliver mail, retry payouts, expire funding, and run reconciliation.
package jobs

import "app/actions"

// All is the job list registered with the queue worker.
var All = []any{
	actions.DeliverNotificationJob{},
	actions.ProcessProviderEventJob{},
	actions.RetryWithdrawalJob{},
	actions.ExpireFundingJob{},
	actions.RunReconciliationJob{},
}
