// Welcome is queued after registration. A mail failure must not roll back the new user or wallet.
package mails

import (
	"context"

	"go.laravel.com/mail"

	"app/models"
)

// Welcome is the registration email.
type Welcome struct {
	User models.User
}

// Build returns the welcome subject and view.
func (m Welcome) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: "Welcome to ZelqoPay, " + m.User.Firstname,
		View:    "mails.welcome",
		Data:    m,
	}
}
