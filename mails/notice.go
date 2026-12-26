package mails

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
)

type Notice struct {
	Firstname string
	Title     string
	Body      string
	Amount    string
	Reference string
	Status    string
}

func (m Notice) Build(ctx context.Context) mail.Message {
	subject := m.Title
	if m.Amount != "" {
		subject = fmt.Sprintf("%s · %s", m.Title, m.Amount)
	}
	return mail.Message{
		Subject: subject,
		View:    "mails.notice",
		Data:    m,
	}
}
