// Notify writes an in-app row and queues email. Mail failure must not roll back the money movement.
package actions

import (
	"context"
	"fmt"
	"log/slog"

	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/mails"
	"app/models"
)

// Notify inserts an idempotent in-app notification and queues delivery.
// A duplicate idempotency key is treated as already sent.
func Notify(ctx context.Context, userID uuid.UUID, typ, idempotency string, payload map[string]any) error {
	note := models.Notification{
		UserID:         userID,
		Type:           typ,
		Payload:        db.JSON[map[string]any]{V: payload},
		Status:         "pending",
		IdempotencyKey: idempotency,
	}
	if err := model.Create(ctx, &note); err != nil {
		if db.IsUniqueViolation(err) {
			return nil
		}
		return err
	}
	_, err := queue.Dispatch(ctx, DeliverNotificationJob{NotificationID: note.ID})
	return err
}

// Deliver sends the notification email. Callers ignore the error so mail failure
// cannot roll back a committed money movement.
func Deliver(ctx context.Context, id uuid.UUID) error {
	note, err := model.Find[models.Notification](ctx, id)
	if err != nil {
		return err
	}
	if note.Status == "sent" {
		return nil
	}

	user, err := model.Find[models.User](ctx, note.UserID)
	if err != nil {
		return err
	}

	note.Attempts++
	if user.Email != nil {
		notice := noticeFor(user, note)
		err = mail.To(mail.Addr(*user.Email)).Send(ctx, notice)
	}
	if err != nil {
		slog.ErrorContext(ctx, "notification mail failed", "notification_id", note.ID, "error", err)
		note.Status = "failed"
		_ = model.Save(ctx, &note)
		return err
	}

	now := date.Now(ctx)
	note.Status = "sent"
	note.SentAt = &now
	return model.Save(ctx, &note)
}

func noticeFor(user models.User, note models.Notification) mails.Notice {
	amount := formatKobo(note.Payload.V["amount_kobo"])
	reference, _ := note.Payload.V["reference"].(string)
	if reference == "" {
		if id, ok := note.Payload.V["transaction_id"].(string); ok {
			reference = id
		}
	}

	notice := mails.Notice{
		Firstname: user.Firstname,
		Amount:    amount,
		Reference: reference,
		Status:    note.Type,
	}

	switch note.Type {
	case "funding_success":
		notice.Title = "Wallet funded"
		notice.Body = "Your ZelqoPay wallet has been credited."
		notice.Status = "success"
	case "transfer_sent":
		notice.Title = "Transfer sent"
		notice.Body = "Your transfer left your wallet successfully."
		notice.Status = "completed"
	case "transfer_received":
		notice.Title = "Money received"
		notice.Body = "A transfer just landed in your ZelqoPay wallet."
		notice.Status = "completed"
	case "withdrawal_pending":
		notice.Title = "Withdrawal submitted"
		notice.Body = "We are sending this payout to your bank account."
		notice.Status = "pending"
	case "withdrawal_success":
		notice.Title = "Withdrawal completed"
		notice.Body = "Your bank payout has been completed."
		notice.Status = "success"
	case "withdrawal_reversed":
		notice.Title = "Withdrawal reversed"
		notice.Body = "The payout could not be completed, so the amount is back in your wallet."
		notice.Status = "reversed"
	case "kyc_pending":
		notice.Title = "KYC received"
		notice.Body = "We received your identity documents and will review them shortly."
		notice.Status = "pending"
	case "kyc_verified":
		notice.Title = "Identity verified"
		notice.Body = "Your ZelqoPay wallet is now verified."
		notice.Status = "verified"
	case "kyc_rejected":
		notice.Title = "KYC needs another look"
		notice.Body = "We could not verify your documents. Please submit them again."
		notice.Status = "rejected"
	default:
		notice.Title = "ZelqoPay update"
		notice.Body = "There is a new update on your ZelqoPay account."
	}
	return notice
}

func formatKobo(value any) string {
	// Display converts kobo to naira. Stored amounts stay integer kobo.
	switch amount := value.(type) {
	case float64:
		return fmt.Sprintf("₦%.2f", amount/100)
	case int64:
		return fmt.Sprintf("₦%.2f", float64(amount)/100)
	case int:
		return fmt.Sprintf("₦%.2f", float64(amount)/100)
	default:
		return ""
	}
}
