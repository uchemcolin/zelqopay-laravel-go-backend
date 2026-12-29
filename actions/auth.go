// Auth actions hash passwords, create wallets, and issue API tokens. OTP codes are stored hashed, never in plaintext.
package actions

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
	"app/support"
)

// AuthResult is the token and user returned after register, password login, or OTP verify.
type AuthResult struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

// Register creates a user, hashes the password, opens a wallet, and issues an API token.
func Register(ctx context.Context, firstname, middlename, lastname, email, phone, password string) (*AuthResult, error) {
	if err := Boot(ctx); err != nil {
		return nil, err
	}

	firstname = strings.TrimSpace(firstname)
	middlename = strings.TrimSpace(middlename)
	lastname = strings.TrimSpace(lastname)
	email = strings.TrimSpace(strings.ToLower(email))
	if firstname == "" || lastname == "" {
		return nil, support.Unprocessable("firstname and lastname are required")
	}
	if email == "" && strings.TrimSpace(phone) == "" {
		return nil, support.Unprocessable("email or phone is required")
	}

	normalizedPhone, err := support.NormalizePhone(phone)
	if err != nil {
		return nil, err
	}

	// Passwords are stored hashed. The plaintext never goes to the database.
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}

	user := models.User{
		Firstname: firstname,
		Lastname:  lastname,
		Password:  hashed,
		Role:      models.RoleUser,
		KYCStatus: models.KYCUnverified,
		Status:    models.StatusActive,
	}
	if middlename != "" {
		user.Middlename = &middlename
	}
	if email != "" {
		user.Email = &email
	}
	if normalizedPhone != "" {
		user.Phone = &normalizedPhone
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			if db.IsUniqueViolation(err) {
				return support.Conflict("an account with that email or phone already exists")
			}
			return err
		}
		if _, err := CreateWalletForUser(ctx, &user); err != nil {
			return err
		}
		return Audit(ctx, "user", &user.ID, "user.registered", "user", &user.ID, nil, map[string]any{"email": email, "phone": normalizedPhone}, nil)
	})
	if err != nil {
		return nil, err
	}

	if user.Email != nil {
		// Mail failure must not roll back registration: the user and wallet already committed.
		queueMail(ctx, *user.Email, mails.Welcome{User: user})
	}

	return issueToken(ctx, user, "register")
}

// LoginPassword checks email or phone plus password and issues an API token.
func LoginPassword(ctx context.Context, login, password, device string) (*AuthResult, error) {
	user, err := findUserByLogin(ctx, login)
	if err != nil || user.Status != models.StatusActive || !hash.Check(password, user.Password) {
		return nil, support.Unauthorized("invalid credentials")
	}
	return issueToken(ctx, user, device)
}

// RequestOTP creates a hashed login challenge. The response does not reveal whether the email exists,
// except when debug is on and a matching user was found.
func RequestOTP(ctx context.Context, email, ip string, debug bool) (map[string]any, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	code, err := support.RandomOTP()
	if err != nil {
		return nil, err
	}

	user, userErr := model.Query[models.User]().WhereEq("email", email).First(ctx)
	challenge := models.EmailOTPChallenge{
		Email:       email,
		Purpose:     models.OTPLogin,
		CodeHash:    support.SHA256Hex(code), // hashed OTP; plaintext is only mailed
		ExpiresAt:   date.Now(ctx).Add(10 * time.Minute),
		MaxAttempts: 5,
	}
	if ip != "" {
		challenge.RequestIP = &ip
	}
	if userErr == nil {
		challenge.UserID = &user.ID
		queueMail(ctx, email, mails.LoginOTP{Code: code, Firstname: user.Firstname})
	}
	if err := model.Create(ctx, &challenge); err != nil {
		return nil, err
	}

	payload := map[string]any{"message": "If that email exists, a login code has been sent."}
	if debug && userErr == nil {
		payload["debug_code"] = code
	}
	return payload, nil
}

// VerifyOTP checks the hashed code, consumes the challenge, and issues an API token.
func VerifyOTP(ctx context.Context, email, code, device string) (*AuthResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	challenge, err := model.Query[models.EmailOTPChallenge]().
		WhereEq("email", email).
		WhereEq("purpose", models.OTPLogin).
		WhereNull("consumed_at").
		OrderByDesc("created_at").
		First(ctx)
	if err != nil {
		return nil, support.Unauthorized("invalid or expired code")
	}

	now := date.Now(ctx)
	if now.After(challenge.ExpiresAt) || challenge.AttemptCount >= challenge.MaxAttempts {
		return nil, support.Unauthorized("invalid or expired code")
	}

	challenge.AttemptCount++
	// Compare hashes. The stored challenge never holds the plaintext OTP.
	if support.SHA256Hex(code) != challenge.CodeHash {
		_ = model.Save(ctx, &challenge)
		return nil, support.Unauthorized("invalid or expired code")
	}

	challenge.ConsumedAt = &now
	if err := model.Save(ctx, &challenge); err != nil {
		return nil, err
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil || user.Status != models.StatusActive {
		return nil, support.Unauthorized("invalid or expired code")
	}
	if user.EmailVerifiedAt == nil {
		user.EmailVerifiedAt = &now
		if err := model.Save(ctx, &user); err != nil {
			return nil, err
		}
	}

	return issueToken(ctx, user, device)
}

func queueMail(ctx context.Context, email string, message mail.Mailable) {
	if err := mail.To(mail.Addr(email)).Queue(ctx, message); err != nil {
		slog.ErrorContext(ctx, "mail queue failed", "error", err)
	}
}

func findUserByLogin(ctx context.Context, login string) (models.User, error) {
	login = strings.TrimSpace(login)
	if strings.Contains(login, "@") {
		return model.Query[models.User]().WhereEq("email", strings.ToLower(login)).First(ctx)
	}
	query := model.Query[models.User]()
	for i, phone := range support.PhoneLookupValues(login) {
		if i == 0 {
			query = query.WhereEq("phone", phone)
			continue
		}
		query = query.OrWhereEq("phone", phone)
	}
	return query.First(ctx)
}

func issueToken(ctx context.Context, user models.User, device string) (*AuthResult, error) {
	if device == "" {
		device = "api"
	}
	raw, err := support.RandomToken()
	if err != nil {
		return nil, err
	}
	token := models.APIToken{
		UserID:    user.ID,
		TokenHash: support.SHA256Hex(raw), // hashed token; the raw value is returned once
		Name:      device,
	}
	if err := model.Create(ctx, &token); err != nil {
		return nil, err
	}
	user.Password = ""
	return &AuthResult{Token: raw, User: user}, nil
}

// UserFromBearer looks up a hashed API token and returns the active user, or nil.
func UserFromBearer(ctx context.Context, raw string) (*models.User, error) {
	if raw == "" {
		return nil, nil
	}
	// Lookup uses the hash. The raw bearer token is never stored.
	token, err := model.Query[models.APIToken]().
		WhereEq("token_hash", support.SHA256Hex(raw)).
		WhereNull("revoked_at").
		First(ctx)
	if err != nil {
		return nil, nil
	}
	if token.ExpiresAt != nil && date.Now(ctx).After(*token.ExpiresAt) {
		return nil, nil
	}
	now := date.Now(ctx)
	if token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) >= 5*time.Minute {
		token.LastUsedAt = &now
		_ = model.Save(ctx, &token)
	}

	user, err := model.Find[models.User](ctx, token.UserID)
	if err != nil || user.Status != models.StatusActive {
		return nil, nil
	}
	return &user, nil
}
