// Ledger accounts, wallets, and entries are the money source of truth. Amounts are integer kobo.
package models

import (
	"time"

	"uuid"

	"go.laravel.com/model"
)

// System ledger account codes and the only currency this wallet uses.
const (
	AccountPaystackClearing = "paystack_clearing"
	AccountPayoutClearing   = "payout_clearing"
	CurrencyNGN             = "NGN"
)

// OwnerType is who owns a ledger account.
type OwnerType string

// Owner type values. User wallets are credit-normal; system clearing is debit-normal.
const (
	OwnerUserWallet OwnerType = "user_wallet"
	OwnerSystem     OwnerType = "system"
)

// NormalBalance is the side that increases an account.
type NormalBalance string

// Normal balance values.
const (
	NormalCredit NormalBalance = "credit"
	NormalDebit  NormalBalance = "debit"
)

// LedgerAccount is a named account. CachedBalanceKobo is rebuilt from ledger entries after each post.
type LedgerAccount struct {
	model.Model

	ID                 uuid.UUID     `json:"id"`
	Code               string        `json:"code"`
	Name               string        `json:"name"`
	OwnerType          OwnerType     `json:"owner_type"`
	UserID             *uuid.UUID    `json:"user_id"`
	Currency           string        `json:"currency"`
	NormalBalance      NormalBalance `json:"normal_balance"`
	CachedBalanceKobo  *int64        `json:"cached_balance_kobo"` // display cache; spendable balance is the entry sum
	CachedAt           *time.Time    `json:"cached_at"`
	CreatedAt          time.Time     `json:"created_at"`
}

// Wallet binds a user to one ledger account.
type Wallet struct {
	model.Model

	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	LedgerAccountID uuid.UUID `json:"ledger_account_id"`
	Currency        string    `json:"currency"`
	CreatedAt       time.Time `json:"created_at"`
}

// Direction is the side of a ledger entry.
type Direction string

// Direction values. Amounts stay positive kobo; direction carries the sign.
const (
	Debit  Direction = "debit"
	Credit Direction = "credit"
)

// LedgerEntry is one immutable posting line. AmountKobo is always positive.
type LedgerEntry struct {
	model.Model

	ID              uuid.UUID `json:"id"`
	TransactionID   uuid.UUID `json:"transaction_id"`
	LedgerAccountID uuid.UUID `json:"ledger_account_id"`
	Direction       Direction `json:"direction"`
	AmountKobo      int64     `json:"amount_kobo"`
	Currency        string    `json:"currency"`
	CreatedAt       time.Time `json:"created_at"`
}
