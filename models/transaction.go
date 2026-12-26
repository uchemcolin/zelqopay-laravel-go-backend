package models

import (
	"time"

	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type TxType string

const (
	TxFunding    TxType = "funding"
	TxTransfer   TxType = "transfer"
	TxWithdrawal TxType = "withdrawal"
	TxReversal   TxType = "reversal"
)

type TxStatus string

const (
	StatusInitiated TxStatus = "initiated"
	StatusPending   TxStatus = "pending"
	StatusSuccess   TxStatus = "success"
	StatusCompleted TxStatus = "completed"
	StatusFailed    TxStatus = "failed"
	StatusExpired   TxStatus = "expired"
	StatusReversed  TxStatus = "reversed"
)

type Transaction struct {
	model.Model

	ID                    uuid.UUID           `json:"id"`
	Type                  TxType              `json:"type"`
	Status                TxStatus            `json:"status"`
	AmountKobo            int64               `json:"amount_kobo"`
	Currency              string              `json:"currency"`
	Reference             string              `json:"reference"`
	IdempotencyKey        *string             `json:"idempotency_key"`
	InitiatorUserID       *uuid.UUID          `json:"initiator_user_id"`
	CounterpartyUserID    *uuid.UUID          `json:"counterparty_user_id"`
	WalletID              *uuid.UUID          `json:"wallet_id"`
	Provider              *string             `json:"provider"`
	ProviderReference     *string             `json:"provider_reference"`
	FailureReason         *string             `json:"failure_reason"`
	ReversedTransactionID *uuid.UUID          `json:"reversed_transaction_id"`
	Metadata              db.JSON[map[string]any] `json:"metadata" db:",default"`
	ExpiresAt             *time.Time          `json:"expires_at"`
	CreatedAt             time.Time           `json:"created_at"`
	UpdatedAt             time.Time           `json:"updated_at"`
}
