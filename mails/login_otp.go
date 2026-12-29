// LoginOTP mails a one-time login code. The database stores only the hash of that code.
package mails

import (
	"context"

	"go.laravel.com/mail"
)

// LoginOTP is the login-code email. Code is the plaintext mailed to the user, never persisted.
type LoginOTP struct {
	Code      string
	Firstname string
}

// Build returns the login-code subject and view.
func (m LoginOTP) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: m.Code + " is your ZelqoPay login code",
		View:    "mails.login-otp",
		Data:    m,
	}
}
