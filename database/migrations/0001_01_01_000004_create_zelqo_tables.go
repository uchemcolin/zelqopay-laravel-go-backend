// createZelqoTables creates wallet, ledger, KYC, payout, webhook, and ops tables with money and auth constraints.
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createZelqoTables(ctx context.Context) error {
	// api_tokens stores hashed bearer tokens. Unique token_hash so a stolen dump cannot replay the raw token.
	if err := schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.String("token_hash").Length(64).Unique()
		table.String("name")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamp("created_at")
	}); err != nil {
		return err
	}

	// email_otp_challenges stores hashed OTP codes. Index on email+purpose for the latest unused challenge.
	if err := schema.Create(ctx, "email_otp_challenges", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("email")
		table.String("purpose")
		table.String("code_hash").Length(64)
		table.Timestamp("expires_at")
		table.Timestamp("consumed_at").Nullable()
		table.Integer("attempt_count").Default(0)
		table.Integer("max_attempts").Default(5)
		table.String("request_ip").Nullable()
		table.Timestamp("created_at")
		table.Index("email", "purpose")
	}); err != nil {
		return err
	}

	// ledger_accounts is the money source of truth. Unique code, unique user_id for one wallet account.
	// cached_balance_kobo is rebuilt from ledger entries after each post.
	if err := schema.Create(ctx, "ledger_accounts", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("code").Unique()
		table.String("name")
		table.String("owner_type")
		table.ForeignUUID("user_id").Nullable().Unique().Constrained().CascadeOnDelete()
		table.String("currency").Length(3).Default("NGN")
		table.String("normal_balance")
		table.BigInteger("cached_balance_kobo").Nullable()
		table.Timestamp("cached_at").Nullable()
		table.Timestamp("created_at")
	}); err != nil {
		return err
	}

	// wallets binds one user to one ledger account.
	if err := schema.Create(ctx, "wallets", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Unique().Constrained().CascadeOnDelete()
		table.ForeignUUID("ledger_account_id").Unique().References("ledger_accounts").CascadeOnDelete()
		table.String("currency").Length(3).Default("NGN")
		table.Timestamp("created_at")
	}); err != nil {
		return err
	}

	// transactions records money movement in kobo.
	// Unique (initiator_user_id, type, idempotency_key) makes retries replay instead of posting twice.
	// Unique provider_reference matches webhooks and settlement lines.
	if err := schema.Create(ctx, "transactions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("type")
		table.String("status")
		table.BigInteger("amount_kobo")
		table.String("currency").Length(3).Default("NGN")
		table.String("reference").Unique()
		table.String("idempotency_key").Nullable()
		table.ForeignUUID("initiator_user_id").Nullable().References("users").NullOnDelete()
		table.ForeignUUID("counterparty_user_id").Nullable().References("users").NullOnDelete()
		table.ForeignUUID("wallet_id").Nullable().Constrained().NullOnDelete()
		table.String("provider").Nullable()
		table.String("provider_reference").Nullable().Unique()
		table.Text("failure_reason").Nullable()
		table.UUID("reversed_transaction_id").Nullable()
		table.JSONB("metadata").Default("{}")
		table.Timestamp("expires_at").Nullable()
		table.Timestamps()
		table.Unique("initiator_user_id", "type", "idempotency_key")
		table.Index("status", "type")
		table.Index("created_at")
	}); err != nil {
		return err
	}

	// ledger_entries are immutable debit/credit lines in kobo. RestrictOnDelete keeps history if an account is referenced.
	if err := schema.Create(ctx, "ledger_entries", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("transaction_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("ledger_account_id").Constrained().RestrictOnDelete()
		table.String("direction")
		table.BigInteger("amount_kobo")
		table.String("currency").Length(3).Default("NGN")
		table.Timestamp("created_at")
		table.Index("ledger_account_id", "id")
		table.Index("transaction_id")
	}); err != nil {
		return err
	}

	// kyc_submissions stores identity review rows. Document keys point at private disk files.
	if err := schema.Create(ctx, "kyc_submissions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.String("status")
		table.String("document_type")
		table.String("document_front_key")
		table.String("document_back_key").Nullable()
		table.String("selfie_key").Nullable()
		table.ForeignUUID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.Text("reason").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	// bank_accounts stores encrypted account numbers. last4 is safe to show in the UI.
	if err := schema.Create(ctx, "bank_accounts", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.String("bank_code")
		table.Text("account_number_encrypted")
		table.String("account_last4").Length(4)
		table.String("account_name")
		table.String("recipient_code").Nullable()
		table.Boolean("is_default").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	// payment_provider_events stores webhooks. Unique (provider, event_id) so a replay is ignored.
	if err := schema.Create(ctx, "payment_provider_events", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("provider")
		table.String("event_id")
		table.String("event_type")
		table.ForeignUUID("transaction_id").Nullable().Constrained().NullOnDelete()
		table.JSONB("payload")
		table.Boolean("signature_valid")
		table.Timestamp("processed_at").Nullable()
		table.Text("processing_error").Nullable()
		table.Timestamp("created_at")
		table.Unique("provider", "event_id")
	}); err != nil {
		return err
	}

	// notifications are in-app rows. Unique idempotency_key so a retried money action does not mail twice.
	if err := schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.JSONB("payload")
		table.String("status")
		table.Integer("attempts").Default(0)
		table.String("idempotency_key").Unique()
		table.Timestamp("sent_at").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	// audit_logs records actor, action, and before/after JSON. Indexes support target and correlation lookup.
	if err := schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("actor_type")
		table.UUID("actor_id").Nullable()
		table.String("action")
		table.String("target_type")
		table.UUID("target_id").Nullable()
		table.JSONB("before").Nullable()
		table.JSONB("after").Nullable()
		table.String("correlation_id")
		table.String("ip").Nullable()
		table.Timestamp("created_at")
		table.Index("target_type", "target_id")
		table.Index("correlation_id")
		table.Index("created_at")
	}); err != nil {
		return err
	}

	// settlement_reports is one ingested provider file. Unique provider+date+source for idempotent ingest.
	if err := schema.Create(ctx, "settlement_reports", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("provider")
		table.Date("report_date")
		table.String("source")
		table.Timestamp("ingested_at")
		table.Timestamp("created_at")
		table.Unique("provider", "report_date", "source")
	}); err != nil {
		return err
	}

	// settlement_lines are provider rows in kobo, matched by provider_reference.
	if err := schema.Create(ctx, "settlement_lines", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("report_id").References("settlement_reports").CascadeOnDelete()
		table.String("provider_reference")
		table.BigInteger("amount_kobo")
		table.String("status")
		table.Timestamp("occurred_at").Nullable()
		table.Timestamp("created_at")
	}); err != nil {
		return err
	}

	// reconciliation_runs records one match pass and its matched/discrepancy counts.
	if err := schema.Create(ctx, "reconciliation_runs", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("trigger")
		table.ForeignUUID("triggered_by").Nullable().References("users").NullOnDelete()
		table.ForeignUUID("report_id").Nullable().References("settlement_reports").NullOnDelete()
		table.String("status")
		table.Integer("matched_count").Default(0)
		table.Integer("discrepancy_count").Default(0)
		table.JSONB("summary").Default("{}")
		table.Timestamp("started_at")
		table.Timestamp("finished_at").Nullable()
	}); err != nil {
		return err
	}

	// reconciliation_discrepancies stores unmatched or mismatched kobo amounts for a run.
	if err := schema.Create(ctx, "reconciliation_discrepancies", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("run_id").References("reconciliation_runs").CascadeOnDelete()
		table.String("type")
		table.ForeignUUID("transaction_id").Nullable().Constrained().NullOnDelete()
		table.String("provider_reference").Nullable()
		table.BigInteger("expected_kobo").Nullable()
		table.BigInteger("actual_kobo").Nullable()
		table.JSONB("details").Default("{}")
		table.Timestamp("created_at")
	}); err != nil {
		return err
	}

	// app_settings holds keyed JSON. Money limits are stored in kobo.
	return schema.Create(ctx, "app_settings", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("key").Unique()
		table.JSONB("value")
		table.Timestamp("updated_at")
	})
}
