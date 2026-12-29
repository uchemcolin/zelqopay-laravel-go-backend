// Withdrawal debits the wallet into payout clearing, then talks to Paystack. A provider failure writes a reversing credit.
package actions

import (
	"context"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support"
)

// SaveBankAccount stores an encrypted account number and a Paystack recipient code.
func SaveBankAccount(ctx context.Context, user models.User, bankCode, accountNumber, accountName string) (*models.BankAccount, error) {
	if len(accountNumber) < 10 {
		return nil, support.Unprocessable("account number must be 10 digits")
	}

	recipient, err := services.From(ctx).Paystack.CreateRecipient(ctx, accountName, accountNumber, bankCode)
	if err != nil {
		return nil, err
	}

	account := models.BankAccount{
		UserID:                 user.ID,
		BankCode:               bankCode,
		AccountNumberEncrypted: crypt.NewEncrypted(accountNumber),
		AccountLast4:           accountNumber[len(accountNumber)-4:],
		AccountName:            accountName,
		RecipientCode:          &recipient,
		IsDefault:              true,
	}
	if err := model.Create(ctx, &account); err != nil {
		return nil, err
	}
	return &account, nil
}

// Withdraw debits kobo from the wallet into payout clearing, then asks Paystack to pay the bank.
// KYC must be verified. A repeated idempotency key returns the original transaction.
func Withdraw(ctx context.Context, user models.User, bankID string, amount int64, idempotency string) (*models.Transaction, error) {
	if err := Boot(ctx); err != nil {
		return nil, err
	}
	if !user.IsVerified() {
		return nil, support.Forbidden("verify your identity before withdrawing")
	}
	if amount <= 0 {
		return nil, support.Unprocessable("amount must be positive")
	}
	if idempotency == "" {
		return nil, support.Unprocessable("idempotency key is required")
	}
	// amount is kobo. The withdrawal cap is also stored in kobo.
	if max := SettingInt(ctx, SettingWithdrawalMax, 50_000_000); amount > max {
		return nil, support.Unprocessable("amount exceeds the withdrawal limit")
	}
	// Idempotency replay: return the original withdrawal before locking wallets.
	if existing, err := findIdempotent(ctx, user.ID, models.TxWithdrawal, idempotency); err == nil {
		return &existing, nil
	}

	bank, err := model.Query[models.BankAccount]().WhereEq("id", bankID).WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		return nil, support.Unprocessable("bank account was not found")
	}

	wallet, err := WalletForUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	payout, err := AccountByCode(ctx, models.AccountPayoutClearing)
	if err != nil {
		return nil, err
	}

	var tx models.Transaction
	err = db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		// UUID lock order on wallet and payout clearing.
		if err := LockAccounts(ctx, wallet.LedgerAccountID, payout.ID); err != nil {
			return err
		}
		// Spendable balance is rebuilt from ledger entries, in kobo.
		balance, err := BalanceKobo(ctx, wallet.LedgerAccountID)
		if err != nil {
			return err
		}
		if balance < amount {
			return support.Unprocessable("insufficient funds")
		}

		ref, err := support.Reference("wdl")
		if err != nil {
			return err
		}
		provider := "paystack"
		if services.From(ctx).Paystack.Mock {
			provider = "mock"
		}

		tx = models.Transaction{
			Type:              models.TxWithdrawal,
			Status:            models.StatusPending,
			AmountKobo:        amount,
			Currency:          models.CurrencyNGN,
			Reference:         ref,
			IdempotencyKey:    &idempotency,
			InitiatorUserID:   &user.ID,
			WalletID:          &wallet.ID,
			Provider:          &provider,
			ProviderReference: &ref,
			Metadata: db.JSON[map[string]any]{V: map[string]any{
				"bank_account_id": bank.ID.String(),
				"account_last4":   bank.AccountLast4,
				"bank_code":       bank.BankCode,
			}},
		}
		if err := model.Create(ctx, &tx); err != nil {
			if db.IsUniqueViolation(err) {
				existing, findErr := findIdempotent(ctx, user.ID, models.TxWithdrawal, idempotency)
				if findErr != nil {
					return err
				}
				tx = existing
				return errIdempotentReplay
			}
			return err
		}

		if err := Post(ctx, &tx, []Posting{
			{AccountID: wallet.LedgerAccountID, Direction: models.Debit, Amount: amount},
			{AccountID: payout.ID, Direction: models.Credit, Amount: amount},
		}); err != nil {
			return err
		}

		return Audit(ctx, "user", &user.ID, "withdrawal.initiated", "transaction", &tx.ID, nil, map[string]any{
			"amount_kobo": amount,
		}, nil)
	})
	if err == errIdempotentReplay {
		return &tx, nil
	}
	if err != nil {
		return nil, err
	}

	recipient := ""
	if bank.RecipientCode != nil {
		recipient = *bank.RecipientCode
	}
	if err := services.From(ctx).Paystack.Transfer(ctx, amount, recipient, tx.Reference, "ZelqoPay withdrawal"); err != nil {
		_ = ReverseWithdrawal(ctx, &tx, err.Error())
		return nil, err
	}

	if services.From(ctx).Paystack.Mock {
		if err := CompleteWithdrawal(ctx, &tx); err != nil {
			return nil, err
		}
	}

	// Mail failure must not roll back money: the debit already committed.
	_ = Notify(ctx, user.ID, "withdrawal_pending", "withdrawal_pending:"+tx.ID.String(), map[string]any{
		"transaction_id": tx.ID.String(),
		"amount_kobo":    amount,
	})

	return &tx, nil
}

// CompleteWithdrawal marks a pending payout successful. A second call is a no-op.
func CompleteWithdrawal(ctx context.Context, tx *models.Transaction) error {
	if tx.Status == models.StatusSuccess {
		return nil
	}
	if tx.Status != models.StatusPending {
		return support.Unprocessable("withdrawal is not pending")
	}
	tx.Status = models.StatusSuccess
	if err := model.Save(ctx, tx); err != nil {
		return err
	}
	if tx.InitiatorUserID != nil {
		_ = Notify(ctx, *tx.InitiatorUserID, "withdrawal_success", "withdrawal_success:"+tx.ID.String(), map[string]any{
			"transaction_id": tx.ID.String(),
			"amount_kobo":    tx.AmountKobo,
		})
	}
	return Audit(ctx, "system", nil, "withdrawal.success", "transaction", &tx.ID, nil, map[string]any{"status": "success"}, nil)
}

// ReverseWithdrawal credits the wallet back from payout clearing when a payout fails.
func ReverseWithdrawal(ctx context.Context, tx *models.Transaction, reason string) error {
	if tx.Status == models.StatusReversed {
		return nil
	}

	wallet, err := model.Find[models.Wallet](ctx, *tx.WalletID)
	if err != nil {
		return err
	}
	payout, err := AccountByCode(ctx, models.AccountPayoutClearing)
	if err != nil {
		return err
	}

	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		fresh, err := model.Find[models.Transaction](ctx, tx.ID)
		if err != nil {
			return err
		}
		if fresh.Status == models.StatusReversed {
			*tx = fresh
			return nil
		}

		// UUID lock order on wallet and payout clearing.
		if err := LockAccounts(ctx, wallet.LedgerAccountID, payout.ID); err != nil {
			return err
		}

		ref, err := support.Reference("rev")
		if err != nil {
			return err
		}
		reversal := models.Transaction{
			Type:                  models.TxReversal,
			Status:                models.StatusCompleted,
			AmountKobo:            fresh.AmountKobo,
			Currency:              models.CurrencyNGN,
			Reference:             ref,
			InitiatorUserID:       fresh.InitiatorUserID,
			WalletID:              fresh.WalletID,
			ReversedTransactionID: &fresh.ID,
			FailureReason:         &reason,
			Metadata:              db.JSON[map[string]any]{V: map[string]any{"reason": reason}},
		}
		if err := model.Create(ctx, &reversal); err != nil {
			return err
		}

		if err := Post(ctx, &reversal, []Posting{
			{AccountID: payout.ID, Direction: models.Debit, Amount: fresh.AmountKobo},
			{AccountID: wallet.LedgerAccountID, Direction: models.Credit, Amount: fresh.AmountKobo},
		}); err != nil {
			return err
		}

		fresh.Status = models.StatusReversed
		fresh.FailureReason = &reason
		if err := model.Save(ctx, &fresh); err != nil {
			return err
		}
		*tx = fresh

		if fresh.InitiatorUserID != nil {
			_ = Notify(ctx, *fresh.InitiatorUserID, "withdrawal_reversed", "withdrawal_reversed:"+fresh.ID.String(), map[string]any{
				"transaction_id": fresh.ID.String(),
				"reason":         reason,
			})
		}

		return Audit(ctx, "system", nil, "withdrawal.reversed", "transaction", &fresh.ID,
			map[string]any{"status": "pending"},
			map[string]any{"status": "reversed", "reason": reason},
			nil)
	})
}
