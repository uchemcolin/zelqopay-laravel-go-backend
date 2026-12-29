// KYC stores the file on the private disk and records a pending submission for admin review.
package actions

import (
	"context"

	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support"
)

// SubmitKYC records a pending identity submission and moves the user to KYCPending.
func SubmitKYC(ctx context.Context, user models.User, documentType, frontKey string, backKey, selfieKey *string) (*models.KYCSubmission, error) {
	if user.KYCStatus == models.KYCPending {
		return nil, support.Conflict("a KYC submission is already pending")
	}
	if user.KYCStatus == models.KYCVerified {
		return nil, support.Conflict("your identity is already verified")
	}

	submission := models.KYCSubmission{
		UserID:           user.ID,
		Status:           models.KYCPending,
		DocumentType:     documentType,
		DocumentFrontKey: frontKey,
		DocumentBackKey:  backKey,
		SelfieKey:        selfieKey,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &submission); err != nil {
			return err
		}
		before := user.KYCStatus
		user.KYCStatus = models.KYCPending
		if err := model.Save(ctx, &user); err != nil {
			return err
		}
		return Audit(ctx, "user", &user.ID, "kyc.submitted", "kyc_submission", &submission.ID,
			map[string]any{"kyc_status": before},
			map[string]any{"kyc_status": models.KYCPending},
			nil)
	})
	if err != nil {
		return nil, err
	}
	_ = Notify(ctx, user.ID, "kyc_pending", "kyc_pending:"+submission.ID.String(), map[string]any{
		"status": models.KYCPending,
	})
	return &submission, nil
}

// ReviewKYC lets an admin approve or reject a pending submission and updates the user's KYC status.
func ReviewKYC(ctx context.Context, admin models.User, submissionID uuid.UUID, approve bool, reason string) (*models.KYCSubmission, error) {
	submission, err := model.Find[models.KYCSubmission](ctx, submissionID)
	if err != nil {
		return nil, err
	}
	if submission.Status != models.KYCPending {
		return nil, support.Unprocessable("this submission is not pending")
	}

	user, err := model.Find[models.User](ctx, submission.UserID)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	status := models.KYCRejected
	if approve {
		status = models.KYCVerified
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		before := map[string]any{"status": submission.Status, "kyc_status": user.KYCStatus}
		submission.Status = status
		submission.ReviewedBy = &admin.ID
		submission.ReviewedAt = &now
		if reason != "" {
			submission.Reason = &reason
		}
		if err := model.Save(ctx, &submission); err != nil {
			return err
		}
		user.KYCStatus = status
		if err := model.Save(ctx, &user); err != nil {
			return err
		}
		_ = Notify(ctx, user.ID, "kyc_"+string(status), "kyc_"+string(status)+":"+submission.ID.String(), map[string]any{
			"status": status,
			"reason": reason,
		})
		return Audit(ctx, "admin", &admin.ID, "kyc.reviewed", "kyc_submission", &submission.ID, before, map[string]any{
			"status":     status,
			"kyc_status": status,
			"reason":     reason,
		}, nil)
	})
	if err != nil {
		return nil, err
	}
	return &submission, nil
}
