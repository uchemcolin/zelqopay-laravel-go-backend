// Boot ensures system ledger accounts exist before the API accepts traffic.
package actions

import "context"

// Boot creates system ledger accounts and default settings if they are missing.
func Boot(ctx context.Context) error {
	if err := EnsureSystemAccounts(ctx); err != nil {
		return err
	}
	return EnsureSettings(ctx)
}
