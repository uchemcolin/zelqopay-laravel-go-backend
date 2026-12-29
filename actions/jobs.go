// Job helpers dispatch queue work after the business row is committed.
package actions

import (
	"context"

	"uuid"

	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// DeliverNotificationJob sends one queued notification email.
type DeliverNotificationJob struct {
	NotificationID uuid.UUID
}

// Handle delivers the notification. Mail failure is recorded on the row and does not undo money.
func (j DeliverNotificationJob) Handle(ctx context.Context) error {
	return Deliver(ctx, j.NotificationID)
}

// ProcessProviderEventJob applies one stored Paystack webhook.
type ProcessProviderEventJob struct {
	EventID uuid.UUID
}

// Handle processes the provider event if it has not already been applied.
func (j ProcessProviderEventJob) Handle(ctx context.Context) error {
	return ProcessProviderEvent(ctx, j.EventID)
}

// RetryWithdrawalJob retries a pending or failed payout.
type RetryWithdrawalJob struct {
	TransactionID uuid.UUID
}

// Handle retries the Paystack transfer. A provider failure reverses the debit.
func (j RetryWithdrawalJob) Handle(ctx context.Context) error {
	tx, err := model.Find[models.Transaction](ctx, j.TransactionID)
	if err != nil {
		return err
	}
	if tx.Status != models.StatusPending && tx.Status != models.StatusFailed {
		return nil
	}

	recipient := ""
	if bankID, ok := tx.Metadata.V["bank_account_id"].(string); ok {
		if id, err := uuid.Parse(bankID); err == nil {
			if bank, err := model.Find[models.BankAccount](ctx, id); err == nil && bank.RecipientCode != nil {
				recipient = *bank.RecipientCode
			}
		}
	}

	if err := services.From(ctx).Paystack.Transfer(ctx, tx.AmountKobo, recipient, tx.Reference, "ZelqoPay withdrawal retry"); err != nil {
		return ReverseWithdrawal(ctx, &tx, err.Error())
	}
	if services.From(ctx).Paystack.Mock {
		return CompleteWithdrawal(ctx, &tx)
	}
	return nil
}

// ExpireFundingJob marks pending funding rows whose checkout window has passed.
type ExpireFundingJob struct{}

// Handle expires pending funding transactions.
func (j ExpireFundingJob) Handle(ctx context.Context) error {
	return ExpirePendingFunding(ctx)
}

// RunReconciliationJob runs the daily settlement match.
type RunReconciliationJob struct{}

// Handle runs reconciliation with trigger "schedule".
func (j RunReconciliationJob) Handle(ctx context.Context) error {
	_, err := RunReconciliation(ctx, "schedule", nil, nil)
	return err
}
