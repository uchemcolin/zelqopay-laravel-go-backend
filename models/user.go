package models

import (
	"context"
	"strings"
	"time"

	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type KYCStatus string

const (
	KYCUnverified KYCStatus = "unverified"
	KYCPending    KYCStatus = "pending"
	KYCVerified   KYCStatus = "verified"
	KYCRejected   KYCStatus = "rejected"
)

type AccountStatus string

const (
	StatusActive    AccountStatus = "active"
	StatusSuspended AccountStatus = "suspended"
)

type User struct {
	model.Model

	ID              uuid.UUID     `json:"id"`
	Firstname       string        `json:"firstname"`
	Middlename      *string       `json:"middlename"`
	Lastname        string        `json:"lastname"`
	Email           *string       `json:"email"`
	Phone           *string       `json:"phone"`
	EmailVerifiedAt *time.Time    `json:"email_verified_at"`
	Password        string        `json:"-"`
	RememberToken   *string       `json:"-"`
	Role            Role          `json:"role" db:",default"`
	KYCStatus       KYCStatus     `json:"kyc_status" db:",default"`
	Status          AccountStatus `json:"status" db:",default"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string { return u.ID.String() }

func (u User) AuthPassword() string { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

func (u User) IsAdmin() bool { return u.Role == RoleAdmin }

func (u User) IsVerified() bool { return u.KYCStatus == KYCVerified }

func (u User) DisplayName() string {
	parts := []string{strings.TrimSpace(u.Firstname)}
	if u.Middlename != nil && strings.TrimSpace(*u.Middlename) != "" {
		parts = append(parts, strings.TrimSpace(*u.Middlename))
	}
	parts = append(parts, strings.TrimSpace(u.Lastname))
	return strings.TrimSpace(strings.Join(parts, " "))
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
