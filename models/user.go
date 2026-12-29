// User is the account record. Password and remember token stay out of JSON.
package models

import (
	"context"
	"strings"
	"time"

	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Role is the account role stored on users.role.
type Role string

// Role values. Admin is required for /admin routes; hiding the UI is not access control.
const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// KYCStatus is the identity-verification state stored on users.kyc_status.
type KYCStatus string

// KYC status values. Verified unlocks withdrawal and raises the funding cap.
const (
	KYCUnverified KYCStatus = "unverified"
	KYCPending    KYCStatus = "pending"
	KYCVerified   KYCStatus = "verified"
	KYCRejected   KYCStatus = "rejected"
)

// AccountStatus is the login gate stored on users.status.
type AccountStatus string

// Account status values. Suspended accounts cannot receive a new API token.
const (
	StatusActive    AccountStatus = "active"
	StatusSuspended AccountStatus = "suspended"
)

// User is a wallet holder or admin. Email and phone are unique when present.
// Password is a bcrypt hash and is never serialized. RememberToken is also hidden.
type User struct {
	model.Model

	ID              uuid.UUID     `json:"id"`
	Firstname       string        `json:"firstname"`
	Middlename      *string       `json:"middlename"`
	Lastname        string        `json:"lastname"`
	Email           *string       `json:"email"`
	Phone           *string       `json:"phone"`
	EmailVerifiedAt *time.Time    `json:"email_verified_at"`
	Password        string        `json:"-"` // hashed password; never returned in JSON
	RememberToken   *string       `json:"-"`
	Role            Role          `json:"role" db:",default"`
	KYCStatus       KYCStatus     `json:"kyc_status" db:",default"`
	Status          AccountStatus `json:"status" db:",default"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

// AuthIdentifier returns the user UUID string used by the auth guard.
func (u User) AuthIdentifier() string { return u.ID.String() }

// AuthPassword returns the stored password hash for credential checks.
func (u User) AuthPassword() string { return u.Password }

// AuthRememberToken returns the remember-me token, or empty when none is set.
func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

// IsAdmin reports whether the user may call admin routes.
func (u User) IsAdmin() bool { return u.Role == RoleAdmin }

// IsVerified reports whether KYC is verified. Withdrawal and higher funding require this.
func (u User) IsVerified() bool { return u.KYCStatus == KYCVerified }

// DisplayName joins first, optional middle, and last name for wallet labels and mail.
func (u User) DisplayName() string {
	parts := []string{strings.TrimSpace(u.Firstname)}
	if u.Middlename != nil && strings.TrimSpace(*u.Middlename) != "" {
		parts = append(parts, strings.TrimSpace(*u.Middlename))
	}
	parts = append(parts, strings.TrimSpace(u.Lastname))
	return strings.TrimSpace(strings.Join(parts, " "))
}

// CurrentUser returns the authenticated user from ctx, or nil when the request is anonymous.
func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
