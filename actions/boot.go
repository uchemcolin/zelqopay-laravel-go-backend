// Boot ensures system ledger accounts exist before the API accepts traffic.
package actions

import "context"

func Boot(ctx context.Context) error {
	if err := EnsureSystemAccounts(ctx); err != nil {
		return err
	}
	return EnsureSettings(ctx)
}
