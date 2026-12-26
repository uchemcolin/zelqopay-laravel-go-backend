package models

import (
	"time"

	"uuid"

	"go.laravel.com/model"
)

type APIToken struct {
	model.Model

	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	TokenHash  string     `json:"-"`
	Name       string     `json:"name"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (APIToken) TableName() string { return "api_tokens" }

type OTPPurpose string

const (
	OTPLogin       OTPPurpose = "login"
	OTPVerifyEmail OTPPurpose = "verify_email"
)

type EmailOTPChallenge struct {
	model.Model

	ID           uuid.UUID  `json:"id"`
	UserID       *uuid.UUID `json:"user_id"`
	Email        string     `json:"email"`
	Purpose      OTPPurpose `json:"purpose"`
	CodeHash     string     `json:"-"`
	ExpiresAt    time.Time  `json:"expires_at"`
	ConsumedAt   *time.Time `json:"consumed_at"`
	AttemptCount int        `json:"attempt_count" db:",default"`
	MaxAttempts  int        `json:"max_attempts" db:",default"`
	RequestIP    *string    `json:"request_ip"`
	CreatedAt    time.Time  `json:"created_at"`
}

func (EmailOTPChallenge) TableName() string { return "email_otp_challenges" }
