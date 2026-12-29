// API tokens and OTP challenges store hashes. Raw tokens and OTP codes never go in the database.
package models

import (
	"time"

	"uuid"

	"go.laravel.com/model"
)

// APIToken is a hashed bearer token. TokenHash is SHA-256 of the raw token and is hidden from JSON.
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

// TableName maps APIToken to api_tokens.
func (APIToken) TableName() string { return "api_tokens" }

// OTPPurpose is why an email challenge was issued.
type OTPPurpose string

// OTP purpose values.
const (
	OTPLogin       OTPPurpose = "login"
	OTPVerifyEmail OTPPurpose = "verify_email"
)

// EmailOTPChallenge stores a hashed OTP. CodeHash is SHA-256 of the mailed code.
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

// TableName maps EmailOTPChallenge to email_otp_challenges.
func (EmailOTPChallenge) TableName() string { return "email_otp_challenges" }
