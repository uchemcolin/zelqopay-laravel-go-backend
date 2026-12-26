package mails

import (
	"context"

	"go.laravel.com/mail"
)

type LoginOTP struct {
	Code      string
	Firstname string
}

func (m LoginOTP) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: m.Code + " is your ZelqoPay login code",
		View:    "mails.login-otp",
		Data:    m,
	}
}
