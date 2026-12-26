package models

import (
	"time"

	"uuid"

	"go.laravel.com/crypt"
	"go.laravel.com/model"
)

type KYCSubmission struct {
	model.Model

	ID               uuid.UUID  `json:"id"`
	UserID           uuid.UUID  `json:"user_id"`
	Status           KYCStatus  `json:"status"`
	DocumentType     string     `json:"document_type"`
	DocumentFrontKey string     `json:"-"`
	DocumentBackKey  *string    `json:"-"`
	SelfieKey        *string    `json:"-"`
	ReviewedBy       *uuid.UUID `json:"reviewed_by"`
	ReviewedAt       *time.Time `json:"reviewed_at"`
	Reason           *string    `json:"reason"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (KYCSubmission) TableName() string { return "kyc_submissions" }

type BankAccount struct {
	model.Model

	ID                     uuid.UUID                 `json:"id"`
	UserID                 uuid.UUID                 `json:"user_id"`
	BankCode               string                    `json:"bank_code"`
	AccountNumberEncrypted crypt.Encrypted[string]   `json:"-"`
	AccountLast4           string                    `json:"account_last4"`
	AccountName            string                    `json:"account_name"`
	RecipientCode          *string                   `json:"recipient_code"`
	IsDefault              bool                      `json:"is_default" db:",default"`
	CreatedAt              time.Time                 `json:"created_at"`
	UpdatedAt              time.Time                 `json:"updated_at"`
}
