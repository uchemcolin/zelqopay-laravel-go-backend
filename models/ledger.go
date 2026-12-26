package models

import (
	"time"

	"uuid"

	"go.laravel.com/model"
)

const (
	AccountPaystackClearing = "paystack_clearing"
	AccountPayoutClearing   = "payout_clearing"
	CurrencyNGN             = "NGN"
)

type OwnerType string

const (
	OwnerUserWallet OwnerType = "user_wallet"
	OwnerSystem     OwnerType = "system"
)

type NormalBalance string

const (
	NormalCredit NormalBalance = "credit"
	NormalDebit  NormalBalance = "debit"
)

type LedgerAccount struct {
	model.Model

	ID                 uuid.UUID     `json:"id"`
	Code               string        `json:"code"`
	Name               string        `json:"name"`
	OwnerType          OwnerType     `json:"owner_type"`
	UserID             *uuid.UUID    `json:"user_id"`
	Currency           string        `json:"currency"`
	NormalBalance      NormalBalance `json:"normal_balance"`
	CachedBalanceKobo  *int64        `json:"cached_balance_kobo"`
	CachedAt           *time.Time    `json:"cached_at"`
	CreatedAt          time.Time     `json:"created_at"`
}

type Wallet struct {
	model.Model

	ID              uuid.UUID `json:"id"`
	UserID          uuid.UUID `json:"user_id"`
	LedgerAccountID uuid.UUID `json:"ledger_account_id"`
	Currency        string    `json:"currency"`
	CreatedAt       time.Time `json:"created_at"`
}

type Direction string

const (
	Debit  Direction = "debit"
	Credit Direction = "credit"
)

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
