// Funding creates a pending transaction and checkout URL. CreditFunding is idempotent on provider event id.
package actions

import (
	"context"
	"fmt"
	"time"

	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
	"app/support"
)

// FundingResult is the pending funding transaction and the checkout URL the client should open.
type FundingResult struct {
	Transaction      models.Transaction `json:"transaction"`
	AuthorizationURL string             `json:"authorization_url"`
}

// InitiateFunding creates a pending funding row in kobo and asks Paystack for a checkout URL.
// A repeated idempotency key returns the original transaction.
func InitiateFunding(ctx context.Context, user models.User, amount int64, idempotency string) (*FundingResult, error) {
	if err := Boot(ctx); err != nil {
		return nil, err
	}
	if amount <= 0 {
		return nil, support.Unprocessable("amount must be positive")
	}
	if idempotency == "" {
		return nil, support.Unprocessable("idempotency key is required")
	}

	// Idempotency replay: return the original funding row and checkout URL.
	if existing, err := findIdempotent(ctx, user.ID, models.TxFunding, idempotency); err == nil {
		url, _ := existing.Metadata.V["authorization_url"].(string)
		return &FundingResult{Transaction: existing, AuthorizationURL: url}, nil
	}

	if !user.IsVerified() {
		// Unverified funding cap is stored in kobo.
		if limit := SettingInt(ctx, SettingUnverifiedFundingLimit, 5_000_000); amount > limit {
			return nil, support.Forbidden("verify your identity to fund above the unverified limit")
		}
	}

	wallet, err := WalletForUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	ref, err := support.Reference("fund")
	if err != nil {
		return nil, err
	}

	ttl := time.Duration(SettingInt(ctx, SettingFundingTTL, 1800)) * time.Second
	expires := date.Now(ctx).Add(ttl)
	provider := "paystack"
	if services.From(ctx).Paystack.Mock {
		provider = "mock"
	}

	tx := models.Transaction{
		Type:              models.TxFunding,
		Status:            models.StatusInitiated,
		AmountKobo:        amount,
		Currency:          models.CurrencyNGN,
		Reference:         ref,
		IdempotencyKey:    &idempotency,
		InitiatorUserID:   &user.ID,
		WalletID:          &wallet.ID,
		Provider:          &provider,
		ProviderReference: &ref,
		Metadata:          db.JSON[map[string]any]{V: map[string]any{}},
		ExpiresAt:         &expires,
	}
	if err := model.Create(ctx, &tx); err != nil {
		if db.IsUniqueViolation(err) {
			existing, findErr := findIdempotent(ctx, user.ID, models.TxFunding, idempotency)
			if findErr != nil {
				return nil, err
			}
			url, _ := existing.Metadata.V["authorization_url"].(string)
			return &FundingResult{Transaction: existing, AuthorizationURL: url}, nil
		}
		return nil, err
	}

	email := "user@zelqopay.local"
	if user.Email != nil {
		email = *user.Email
	}

	init, err := services.From(ctx).Paystack.Initialize(ctx, email, amount, ref, services.From(ctx).AppURL+"/fund/callback")
	if err != nil {
		reason := err.Error()
		tx.Status = models.StatusFailed
		tx.FailureReason = &reason
		_ = model.Save(ctx, &tx)
		return nil, err
	}

	tx.Status = models.StatusPending
	tx.Metadata = db.JSON[map[string]any]{V: map[string]any{
		"authorization_url": init.AuthorizationURL,
		"access_code":       init.AccessCode,
	}}
	if err := model.Save(ctx, &tx); err != nil {
		return nil, err
	}

	_ = Audit(ctx, "user", &user.ID, "funding.initiated", "transaction", &tx.ID, nil, map[string]any{
		"amount_kobo": amount,
		"reference":   ref,
	}, nil)

	return &FundingResult{Transaction: tx, AuthorizationURL: init.AuthorizationURL}, nil
}

// CreditFunding posts the clearing debit and wallet credit. A second call on a successful row is a no-op.
func CreditFunding(ctx context.Context, tx *models.Transaction) error {
	if tx.Type != models.TxFunding {
		return support.Unprocessable("not a funding transaction")
	}
	if tx.Status == models.StatusSuccess {
		return nil
	}
	if tx.Status != models.StatusPending && tx.Status != models.StatusInitiated {
		return support.Unprocessable("funding is not pending")
	}

	wallet, err := model.Find[models.Wallet](ctx, *tx.WalletID)
	if err != nil {
		return err
	}
	clearing, err := AccountByCode(ctx, models.AccountPaystackClearing)
	if err != nil {
		return err
	}

	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		fresh, err := model.Find[models.Transaction](ctx, tx.ID)
		if err != nil {
			return err
		}
		// Idempotent credit: a webhook replay that already succeeded must not post again.
		if fresh.Status == models.StatusSuccess {
			*tx = fresh
			return nil
		}

		// UUID lock order on wallet and Paystack clearing accounts.
		if err := LockAccounts(ctx, wallet.LedgerAccountID, clearing.ID); err != nil {
			return err
		}

		if err := Post(ctx, &fresh, []Posting{
			{AccountID: clearing.ID, Direction: models.Debit, Amount: fresh.AmountKobo},
			{AccountID: wallet.LedgerAccountID, Direction: models.Credit, Amount: fresh.AmountKobo},
		}); err != nil {
			return err
		}

		fresh.Status = models.StatusSuccess
		if err := model.Save(ctx, &fresh); err != nil {
			return err
		}
		*tx = fresh

		if fresh.InitiatorUserID != nil {
			// Mail failure must not roll back money: Notify runs after the ledger post.
			_ = Notify(ctx, *fresh.InitiatorUserID, "funding_success", "funding_success:"+fresh.ID.String(), map[string]any{
				"transaction_id": fresh.ID.String(),
				"amount_kobo":    fresh.AmountKobo,
			})
		}

		return Audit(ctx, "system", nil, "funding.success", "transaction", &fresh.ID, nil, map[string]any{
			"amount_kobo": fresh.AmountKobo,
		}, nil)
	})
}

// FailFunding marks a funding row failed unless it already reached a terminal status.
func FailFunding(ctx context.Context, tx *models.Transaction, reason string) error {
	if tx.Status == models.StatusSuccess || tx.Status == models.StatusFailed || tx.Status == models.StatusExpired {
		return nil
	}
	tx.Status = models.StatusFailed
	tx.FailureReason = &reason
	return model.Save(ctx, tx)
}

// ExpirePendingFunding marks pending funding rows whose expires_at has passed.
func ExpirePendingFunding(ctx context.Context) error {
	now := date.Now(ctx)
	_, err := db.Table("transactions").
		WhereEq("type", models.TxFunding).
		WhereEq("status", models.StatusPending).
		WhereNotNull("expires_at").
		WhereLe("expires_at", now).
		Update(ctx, db.Values{
			"status":     models.StatusExpired,
			"updated_at": now,
		})
	return err
}

// IngestWebhook stores a provider event once, rejects a bad signature, and queues processing.
func IngestWebhook(ctx context.Context, raw []byte, paystackSig, legacySig string) error {
	client := services.From(ctx).Paystack
	valid := client.VerifySignature(raw, paystackSig, legacySig)

	var payload map[string]any
	if err := jsonUnmarshal(raw, &payload); err != nil {
		return support.Unprocessable("invalid webhook payload")
	}

	eventType, _ := payload["event"].(string)
	eventID := webhookEventID(payload, raw)
	event := models.ProviderEvent{
		Provider:       "paystack",
		EventID:        eventID,
		EventType:      eventType,
		Payload:        db.JSON[map[string]any]{V: payload},
		SignatureValid: valid,
	}
	if err := model.Create(ctx, &event); err != nil {
		if db.IsUniqueViolation(err) {
			// Provider event id is unique, so a webhook replay is accepted and ignored.
			return nil
		}
		return err
	}
	if !valid {
		return support.Unauthorized("invalid webhook signature")
	}

	_, err := queue.Dispatch(ctx, ProcessProviderEventJob{EventID: event.ID})
	return err
}

// ProcessProviderEvent applies a stored webhook to the matching transaction.
func ProcessProviderEvent(ctx context.Context, id uuid.UUID) error {
	event, err := model.Find[models.ProviderEvent](ctx, id)
	if err != nil {
		return err
	}
	if event.ProcessedAt != nil {
		return nil
	}

	data, _ := event.Payload.V["data"].(map[string]any)
	reference, _ := data["reference"].(string)
	if reference == "" {
		msg := "missing reference"
		event.ProcessingError = &msg
		return model.Save(ctx, &event)
	}

	tx, err := model.Query[models.Transaction]().WhereEq("provider_reference", reference).First(ctx)
	if err != nil {
		msg := err.Error()
		event.ProcessingError = &msg
		_ = model.Save(ctx, &event)
		return err
	}
	event.TransactionID = &tx.ID

	switch event.EventType {
	case "charge.success":
		err = CreditFunding(ctx, &tx)
	case "charge.failed":
		err = FailFunding(ctx, &tx, "provider reported failure")
	case "transfer.success":
		err = CompleteWithdrawal(ctx, &tx)
	case "transfer.failed", "transfer.reversed":
		err = ReverseWithdrawal(ctx, &tx, "provider payout failed")
	}

	now := date.Now(ctx)
	if err != nil {
		msg := err.Error()
		event.ProcessingError = &msg
		_ = model.Save(ctx, &event)
		return err
	}
	event.ProcessedAt = &now
	event.ProcessingError = nil
	return model.Save(ctx, &event)
}

func webhookEventID(payload map[string]any, raw []byte) string {
	if data, ok := payload["data"].(map[string]any); ok {
		if id, ok := data["id"]; ok {
			event, _ := payload["event"].(string)
			return fmt.Sprintf("%s:%v", event, id)
		}
	}
	return support.SHA256Hex(string(raw))
}

func jsonUnmarshal(raw []byte, dest any) error {
	return jsonDecode(raw, dest)
}
