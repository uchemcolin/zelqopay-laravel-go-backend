// Notice is the wallet activity email. Amounts in the body are already formatted from kobo.
package mails

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
)

// Notice is a wallet or KYC update mailed after a committed action.
type Notice struct {
	Firstname string
	Title     string
	Body      string
	Amount    string
	Reference string
	Status    string
}

// Build returns the notice subject and view. Mail failure is handled by the caller and must not undo money.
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
