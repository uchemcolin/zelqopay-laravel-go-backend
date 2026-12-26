package mails

import (
	"context"

	"go.laravel.com/mail"

	"app/models"
)

type Welcome struct {
	User models.User
}

func (m Welcome) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: "Welcome to ZelqoPay, " + m.User.Firstname,
		View:    "mails.welcome",
		Data:    m,
	}
}
