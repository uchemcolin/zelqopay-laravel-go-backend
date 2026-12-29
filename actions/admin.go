// Admin reverse and retry write audit rows with before and after state.
package actions

import (
	"context"

	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/support"
)

// ReverseTransaction posts opposite ledger entries for an original transaction and marks it reversed.
func ReverseTransaction(ctx context.Context, admin models.User, id uuid.UUID, reason string) (*models.Transaction, error) {
	if reason == "" {
		return nil, support.Unprocessable("a reversal reason is required")
	}

	original, err := model.Find[models.Transaction](ctx, id)
	if err != nil {
		return nil, err
	}
	if original.Status == models.StatusReversed {
		return nil, support.Conflict("transaction is already reversed")
	}
	if original.Type == models.TxReversal {
		return nil, support.Unprocessable("a reversal cannot be reversed")
	}

	entries, err := model.Query[models.LedgerEntry]().WhereEq("transaction_id", original.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, support.Unprocessable("this transaction has no ledger entries to reverse")
	}

	var reversal models.Transaction
	err = db.Transaction(ctx, func(ctx context.Context) error {
		ids := make([]uuid.UUID, 0, len(entries))
		for _, entry := range entries {
			ids = append(ids, entry.LedgerAccountID)
		}
		// UUID lock order on every account touched by the original entries.
		if err := LockAccounts(ctx, ids...); err != nil {
			return err
		}

		ref, err := support.Reference("rev")
		if err != nil {
			return err
		}
		reversal = models.Transaction{
			Type:                  models.TxReversal,
			Status:                models.StatusCompleted,
			AmountKobo:            original.AmountKobo,
			Currency:              models.CurrencyNGN,
			Reference:             ref,
			InitiatorUserID:       original.InitiatorUserID,
			CounterpartyUserID:    original.CounterpartyUserID,
			WalletID:              original.WalletID,
			ReversedTransactionID: &original.ID,
			FailureReason:         &reason,
			Metadata:              db.JSON[map[string]any]{V: map[string]any{"reason": reason, "admin_id": admin.ID.String()}},
		}
		if err := model.Create(ctx, &reversal); err != nil {
			return err
		}

		postings := make([]Posting, 0, len(entries))
		for _, entry := range entries {
			direction := models.Credit
			if entry.Direction == models.Credit {
				direction = models.Debit
			}
			postings = append(postings, Posting{
				AccountID: entry.LedgerAccountID,
				Direction: direction,
				Amount:    entry.AmountKobo,
			})
		}
		if err := Post(ctx, &reversal, postings); err != nil {
			return err
		}

		before := map[string]any{"status": original.Status}
		original.Status = models.StatusReversed
		original.FailureReason = &reason
		if err := model.Save(ctx, &original); err != nil {
			return err
		}

		return Audit(ctx, "admin", &admin.ID, "transaction.reversed", "transaction", &original.ID, before, map[string]any{
			"status":      models.StatusReversed,
			"reason":      reason,
			"reversal_id": reversal.ID.String(),
		}, nil)
	})
	if err != nil {
		return nil, err
	}
	return &reversal, nil
}

// RetryTransaction re-credits a stuck funding row or queues a withdrawal retry.
func RetryTransaction(ctx context.Context, admin models.User, id uuid.UUID) (*models.Transaction, error) {
	tx, err := model.Find[models.Transaction](ctx, id)
	if err != nil {
		return nil, err
	}

	switch tx.Type {
	case models.TxFunding:
		if tx.Status == models.StatusPending || tx.Status == models.StatusFailed {
			if err := CreditFunding(ctx, &tx); err != nil {
				return nil, err
			}
		}
	case models.TxWithdrawal:
		if tx.Status == models.StatusPending || tx.Status == models.StatusFailed {
			_, err := queue.Dispatch(ctx, RetryWithdrawalJob{TransactionID: tx.ID})
			if err != nil {
				return nil, err
			}
		}
	default:
		return nil, support.Unprocessable("this transaction cannot be retried")
	}

	_ = Audit(ctx, "admin", &admin.ID, "transaction.retried", "transaction", &tx.ID, nil, map[string]any{
		"type":   tx.Type,
		"status": tx.Status,
	}, nil)

	fresh, err := model.Find[models.Transaction](ctx, tx.ID)
	return &fresh, err
}
