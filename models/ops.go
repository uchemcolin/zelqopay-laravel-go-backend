// Ops models cover provider events, notifications, audit, settlement, reconciliation, and settings.
package models

import (
	"time"

	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// ProviderEvent is one inbound webhook. Provider plus EventID is unique so replays are ignored.
type ProviderEvent struct {
	model.Model

	ID              uuid.UUID               `json:"id"`
	Provider        string                  `json:"provider"`
	EventID         string                  `json:"event_id"`
	EventType       string                  `json:"event_type"`
	TransactionID   *uuid.UUID              `json:"transaction_id"`
	Payload         db.JSON[map[string]any] `json:"payload"`
	SignatureValid  bool                    `json:"signature_valid"`
	ProcessedAt     *time.Time              `json:"processed_at"`
	ProcessingError *string                 `json:"processing_error"`
	CreatedAt       time.Time               `json:"created_at"`
}

// TableName maps ProviderEvent to payment_provider_events.
func (ProviderEvent) TableName() string { return "payment_provider_events" }

// Notification is an in-app row plus queued mail. IdempotencyKey is unique.
type Notification struct {
	model.Model

	ID             uuid.UUID               `json:"id"`
	UserID         uuid.UUID               `json:"user_id"`
	Type           string                  `json:"type"`
	Payload        db.JSON[map[string]any] `json:"payload"`
	Status         string                  `json:"status"`
	Attempts       int                     `json:"attempts" db:",default"`
	IdempotencyKey string                  `json:"idempotency_key"`
	SentAt         *time.Time              `json:"sent_at"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`
}

// AuditLog records who did what, with before and after JSON.
type AuditLog struct {
	model.Model

	ID            uuid.UUID               `json:"id"`
	ActorType     string                  `json:"actor_type"`
	ActorID       *uuid.UUID              `json:"actor_id"`
	Action        string                  `json:"action"`
	TargetType    string                  `json:"target_type"`
	TargetID      *uuid.UUID              `json:"target_id"`
	Before        db.JSON[map[string]any] `json:"before"`
	After         db.JSON[map[string]any] `json:"after"`
	CorrelationID string                  `json:"correlation_id"`
	IP            *string                 `json:"ip"`
	CreatedAt     time.Time               `json:"created_at"`
}

// SettlementReport is one ingested provider file. Provider, date, and source are unique.
type SettlementReport struct {
	model.Model

	ID         uuid.UUID `json:"id"`
	Provider   string    `json:"provider"`
	ReportDate time.Time `json:"report_date"`
	Source     string    `json:"source"`
	IngestedAt time.Time `json:"ingested_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// SettlementLine is one provider settlement row. AmountKobo is integer kobo.
type SettlementLine struct {
	model.Model

	ID                uuid.UUID  `json:"id"`
	ReportID          uuid.UUID  `json:"report_id"`
	ProviderReference string     `json:"provider_reference"`
	AmountKobo        int64      `json:"amount_kobo"`
	Status            string     `json:"status"`
	OccurredAt        *time.Time `json:"occurred_at"`
	CreatedAt         time.Time  `json:"created_at"`
}

// ReconciliationRun is one match of settlement lines against internal transactions.
type ReconciliationRun struct {
	model.Model

	ID                uuid.UUID               `json:"id"`
	Trigger           string                  `json:"trigger"`
	TriggeredBy       *uuid.UUID              `json:"triggered_by"`
	ReportID          *uuid.UUID              `json:"report_id"`
	Status            string                  `json:"status"`
	MatchedCount      int                     `json:"matched_count" db:",default"`
	DiscrepancyCount  int                     `json:"discrepancy_count" db:",default"`
	Summary           db.JSON[map[string]any] `json:"summary" db:",default"`
	StartedAt         time.Time               `json:"started_at"`
	FinishedAt        *time.Time              `json:"finished_at"`
}

// ReconciliationDiscrepancy is one unmatched or mismatched settlement finding.
type ReconciliationDiscrepancy struct {
	model.Model

	ID                uuid.UUID               `json:"id"`
	RunID             uuid.UUID               `json:"run_id"`
	Type              string                  `json:"type"`
	TransactionID     *uuid.UUID              `json:"transaction_id"`
	ProviderReference *string                 `json:"provider_reference"`
	ExpectedKobo      *int64                  `json:"expected_kobo"`
	ActualKobo        *int64                  `json:"actual_kobo"`
	Details           db.JSON[map[string]any] `json:"details" db:",default"`
	CreatedAt         time.Time               `json:"created_at"`
}

// AppSetting is a keyed JSON setting. Money limits live here in kobo.
type AppSetting struct {
	model.Model

	ID        uuid.UUID               `json:"id"`
	Key       string                  `json:"key"`
	Value     db.JSON[map[string]any] `json:"value"`
	UpdatedAt time.Time               `json:"updated_at"`
}
