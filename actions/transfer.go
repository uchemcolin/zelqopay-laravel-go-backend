// Transfer looks up an existing idempotency key before locking wallets, so a retry returns the original transaction.
package actions

import (
	"context"
	"strings"

	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support"
)

// Transfer moves kobo from the sender wallet to the recipient wallet.
// Amounts are integer kobo. A repeated idempotency key returns the original
// transaction instead of posting a second debit. Wallet rows are locked in
// UUID order so two concurrent transfers cannot deadlock.
func Transfer(ctx context.Context, sender models.User, recipientLogin, idempotency string, amount int64) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, support.Unprocessable("amount must be positive")
	}
	if idempotency == "" {
		return nil, support.Unprocessable("idempotency key is required")
	}
	// amount is kobo. The transfer cap is also stored in kobo.
	if max := SettingInt(ctx, SettingTransferMax, 100_000_000); amount > max {
		return nil, support.Unprocessable("amount exceeds the transfer limit")
	}

	// Idempotency replay: look up the key before locking wallets so a client
	// retry returns the original transaction without taking row locks.
	if existing, err := findIdempotent(ctx, sender.ID, models.TxTransfer, idempotency); err == nil {
		return &existing, nil
	}

	recipient, err := findUserByLogin(ctx, recipientLogin)
	if err != nil {
		return nil, support.Unprocessable("recipient was not found")
	}
	if recipient.ID == sender.ID {
		return nil, support.Unprocessable("you cannot transfer to yourself")
	}

	senderWallet, err := WalletForUser(ctx, sender.ID)
	if err != nil {
		return nil, err
	}
	recipientWallet, err := WalletForUser(ctx, recipient.ID)
	if err != nil {
		return nil, err
	}

	var tx models.Transaction
	err = db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		// UUID lock order: LockAccounts sorts ledger account ids before FOR UPDATE.
		if err := LockAccounts(ctx, senderWallet.LedgerAccountID, recipientWallet.LedgerAccountID); err != nil {
			return err
		}

		// Spendable balance is rebuilt from ledger entries, in kobo.
		balance, err := BalanceKobo(ctx, senderWallet.LedgerAccountID)
		if err != nil {
			return err
		}
		if balance < amount {
			return support.Unprocessable("insufficient funds")
		}

		ref, err := support.Reference("trf")
		if err != nil {
			return err
		}

		tx = models.Transaction{
			Type:               models.TxTransfer,
			Status:             models.StatusCompleted,
			AmountKobo:         amount,
			Currency:           models.CurrencyNGN,
			Reference:          ref,
			IdempotencyKey:     &idempotency,
			InitiatorUserID:    &sender.ID,
			CounterpartyUserID: &recipient.ID,
			WalletID:           &senderWallet.ID,
			Metadata:           db.JSON[map[string]any]{V: map[string]any{"recipient": recipientLogin}},
		}
		if err := model.Create(ctx, &tx); err != nil {
			if db.IsUniqueViolation(err) {
				// A concurrent retry won the unique (initiator, type, key) race.
				// Return the original row; do not post a second debit.
				existing, findErr := findIdempotent(ctx, sender.ID, models.TxTransfer, idempotency)
				if findErr != nil {
					return err
				}
				tx = existing
				return errIdempotentReplay
			}
			return err
		}

		if err := Post(ctx, &tx, []Posting{
			{AccountID: senderWallet.LedgerAccountID, Direction: models.Debit, Amount: amount},
			{AccountID: recipientWallet.LedgerAccountID, Direction: models.Credit, Amount: amount},
		}); err != nil {
			return err
		}

		return Audit(ctx, "user", &sender.ID, "transfer.completed", "transaction", &tx.ID, nil, map[string]any{
			"amount_kobo": amount,
			"recipient":   recipient.ID.String(),
		}, nil)
	})
	if err == errIdempotentReplay {
		return &tx, nil
	}
	if err != nil {
		return nil, err
	}

	// Mail failure must not roll back money: Notify runs after the ledger commit.
	_ = Notify(ctx, sender.ID, "transfer_sent", "transfer_sent:"+tx.ID.String(), map[string]any{
		"transaction_id": tx.ID.String(),
		"reference":      tx.Reference,
		"amount_kobo":    amount,
	})
	_ = Notify(ctx, recipient.ID, "transfer_received", "transfer_received:"+tx.ID.String(), map[string]any{
		"transaction_id": tx.ID.String(),
		"reference":      tx.Reference,
		"amount_kobo":    amount,
	})

	return &tx, nil
}

var errIdempotentReplay = errString("idempotent replay")

type errString string

// Error returns the sentinel replay message.
func (e errString) Error() string { return string(e) }

func findIdempotent(ctx context.Context, userID uuid.UUID, typ models.TxType, key string) (models.Transaction, error) {
	return model.Query[models.Transaction]().
		WhereEq("initiator_user_id", userID).
		WhereEq("type", typ).
		WhereEq("idempotency_key", key).
		First(ctx)
}

// History lists transactions the user sent or received, newest first.
// limit is capped at 50. A missing or oversized limit falls back to 20.
func History(ctx context.Context, user models.User, cursor, typ, status string, limit int) ([]models.Transaction, *string, error) {
	// Page cap 50: history cannot dump the whole table.
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	query := model.Query[models.Transaction]().
		WhereGroup(func(q *model.Builder[models.Transaction]) *model.Builder[models.Transaction] {
			return q.WhereEq("initiator_user_id", user.ID).OrWhereEq("counterparty_user_id", user.ID)
		}).
		OrderByDesc("id").
		Limit(limit + 1)

	if typ != "" {
		query = query.WhereEq("type", typ)
	}
	if status != "" {
		query = query.WhereEq("status", status)
	}
	if cursor != "" {
		id, err := uuid.Parse(cursor)
		if err != nil {
			return nil, nil, support.Unprocessable("invalid cursor")
		}
		query = query.WhereLt("id", id)
	}

	rows, err := query.Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	var next *string
	if len(rows) > limit {
		cursorID := rows[limit-1].ID.String()
		next = &cursorID
		rows = rows[:limit]
	}
	return rows, next, nil
}

// LookupRecipient trims whitespace from a login string used to find a transfer recipient.
func LookupRecipient(login string) string {
	return strings.TrimSpace(login)
}
