// Ledger posting is the money source of truth. Account rows are locked in UUID order to avoid deadlocks, then cached balances are rebuilt from entries.
package actions

import (
	"context"
	"fmt"
	"sort"

	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support"
)

func WalletCode(userID uuid.UUID) string {
	return "wallet:" + userID.String()
}

func EnsureSystemAccounts(ctx context.Context) error {
	accounts := []models.LedgerAccount{
		{Code: models.AccountPaystackClearing, Name: "Paystack clearing", OwnerType: models.OwnerSystem, Currency: models.CurrencyNGN, NormalBalance: models.NormalDebit},
		{Code: models.AccountPayoutClearing, Name: "Payout clearing", OwnerType: models.OwnerSystem, Currency: models.CurrencyNGN, NormalBalance: models.NormalDebit},
	}

	for _, account := range accounts {
		existing, err := model.Query[models.LedgerAccount]().WhereEq("code", account.Code).First(ctx)
		if err == nil && existing.ID != uuid.Nil() {
			continue
		}
		if err := model.Create(ctx, &account); err != nil && !db.IsUniqueViolation(err) {
			return err
		}
	}

	return nil
}

func CreateWalletForUser(ctx context.Context, user *models.User) (*models.Wallet, error) {
	account := models.LedgerAccount{
		Code:          WalletCode(user.ID),
		Name:          user.DisplayName() + " wallet",
		OwnerType:     models.OwnerUserWallet,
		UserID:        &user.ID,
		Currency:      models.CurrencyNGN,
		NormalBalance: models.NormalCredit,
	}
	if err := model.Create(ctx, &account); err != nil {
		return nil, err
	}

	wallet := models.Wallet{
		UserID:          user.ID,
		LedgerAccountID: account.ID,
		Currency:        models.CurrencyNGN,
	}
	if err := model.Create(ctx, &wallet); err != nil {
		return nil, err
	}

	return &wallet, nil
}

func WalletForUser(ctx context.Context, userID uuid.UUID) (models.Wallet, error) {
	return model.Query[models.Wallet]().WhereEq("user_id", userID).First(ctx)
}

func AccountByCode(ctx context.Context, code string) (models.LedgerAccount, error) {
	return model.Query[models.LedgerAccount]().WhereEq("code", code).First(ctx)
}

func BalanceKobo(ctx context.Context, accountID uuid.UUID) (int64, error) {
	return db.SelectOne[int64](ctx, `
		select coalesce(sum(case when direction = 'credit' then amount_kobo else -amount_kobo end), 0)
		from ledger_entries
		where ledger_account_id = ?
	`, accountID)
}

func DisplayBalanceKobo(ctx context.Context, accountID uuid.UUID) (int64, error) {
	account, err := model.Find[models.LedgerAccount](ctx, accountID)
	if err != nil {
		return 0, err
	}
	if account.CachedBalanceKobo != nil {
		return *account.CachedBalanceKobo, nil
	}
	return BalanceKobo(ctx, accountID)
}

func LockAccounts(ctx context.Context, ids ...uuid.UUID) error {
	// Lock in UUID order so two transfers that touch the same wallets cannot deadlock.
	sorted := append([]uuid.UUID(nil), ids...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].String() < sorted[j].String() })

	for _, id := range sorted {
		_, err := db.Table("ledger_accounts").WhereEq("id", id).LockForUpdate().Value[uuid.UUID](ctx, "id")
		if err != nil {
			return err
		}
	}

	return nil
}

type Posting struct {
	AccountID uuid.UUID
	Direction models.Direction
	Amount    int64
}

func Post(ctx context.Context, tx *models.Transaction, postings []Posting) error {
	var debits, credits int64
	for _, posting := range postings {
		if posting.Amount <= 0 {
			return support.Unprocessable("ledger amounts must be positive")
		}
		if posting.Direction == models.Debit {
			debits += posting.Amount
		} else {
			credits += posting.Amount
		}

		entry := models.LedgerEntry{
			TransactionID:   tx.ID,
			LedgerAccountID: posting.AccountID,
			Direction:       posting.Direction,
			AmountKobo:      posting.Amount,
			Currency:        models.CurrencyNGN,
		}
		if err := model.Create(ctx, &entry); err != nil {
			return err
		}
	}

	if debits != credits {
		return fmt.Errorf("unbalanced ledger posting for transaction %s", tx.ID)
	}

	return refreshCachedBalances(ctx, postings)
}

func refreshCachedBalances(ctx context.Context, postings []Posting) error {
	seen := map[uuid.UUID]struct{}{}
	now := date.Now(ctx)
	for _, posting := range postings {
		if _, ok := seen[posting.AccountID]; ok {
			continue
		}
		seen[posting.AccountID] = struct{}{}
		balance, err := BalanceKobo(ctx, posting.AccountID)
		if err != nil {
			return err
		}
		_, err = db.Table("ledger_accounts").WhereEq("id", posting.AccountID).Update(ctx, db.Values{
			"cached_balance_kobo": balance,
			"cached_at":           now,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func AssertLedgerBalanced(ctx context.Context) error {
	totals, err := db.SelectOne[struct {
		Debits  int64 `db:"debits"`
		Credits int64 `db:"credits"`
	}](ctx, `
		select
			coalesce(sum(case when direction = 'debit' then amount_kobo else 0 end), 0) as debits,
			coalesce(sum(case when direction = 'credit' then amount_kobo else 0 end), 0) as credits
		from ledger_entries
	`)
	if err != nil {
		return err
	}
	if totals.Debits != totals.Credits {
		return fmt.Errorf("global ledger invariant failed: debits=%d credits=%d", totals.Debits, totals.Credits)
	}
	return nil
}
