package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addProductionIndexes(ctx context.Context) error {
	statements := []string{
		`CREATE EXTENSION IF NOT EXISTS pg_trgm`,

		`CREATE INDEX IF NOT EXISTS users_created_at_id_index ON users (created_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS users_status_index ON users (status)`,
		`CREATE INDEX IF NOT EXISTS users_firstname_trgm_index ON users USING gin (firstname gin_trgm_ops)`,
		`CREATE INDEX IF NOT EXISTS users_middlename_trgm_index ON users USING gin (middlename gin_trgm_ops)`,
		`CREATE INDEX IF NOT EXISTS users_lastname_trgm_index ON users USING gin (lastname gin_trgm_ops)`,
		`CREATE INDEX IF NOT EXISTS users_email_trgm_index ON users USING gin (email gin_trgm_ops)`,
		`CREATE INDEX IF NOT EXISTS users_phone_trgm_index ON users USING gin (phone gin_trgm_ops)`,

		`CREATE INDEX IF NOT EXISTS api_tokens_user_id_index ON api_tokens (user_id)`,
		`CREATE INDEX IF NOT EXISTS api_tokens_active_hash_index ON api_tokens (token_hash) WHERE revoked_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS email_otp_challenges_lookup_index ON email_otp_challenges (email, purpose, created_at DESC) WHERE consumed_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS transactions_initiator_created_index ON transactions (initiator_user_id, created_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS transactions_counterparty_created_index ON transactions (counterparty_user_id, created_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS transactions_type_status_created_index ON transactions (type, status, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS transactions_wallet_id_index ON transactions (wallet_id)`,
		`CREATE INDEX IF NOT EXISTS transactions_reference_trgm_index ON transactions USING gin (reference gin_trgm_ops)`,
		`CREATE INDEX IF NOT EXISTS transactions_pending_funding_expires_index ON transactions (expires_at) WHERE type = 'funding' AND status = 'pending' AND expires_at IS NOT NULL`,

		`CREATE INDEX IF NOT EXISTS ledger_entries_account_balance_index ON ledger_entries (ledger_account_id) INCLUDE (direction, amount_kobo)`,

		`CREATE INDEX IF NOT EXISTS kyc_submissions_user_created_index ON kyc_submissions (user_id, created_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS kyc_submissions_status_created_index ON kyc_submissions (status, created_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS kyc_submissions_document_type_index ON kyc_submissions (document_type)`,

		`CREATE INDEX IF NOT EXISTS bank_accounts_user_id_index ON bank_accounts (user_id, created_at DESC)`,

		`CREATE INDEX IF NOT EXISTS payment_provider_events_transaction_id_index ON payment_provider_events (transaction_id)`,
		`CREATE INDEX IF NOT EXISTS payment_provider_events_unprocessed_index ON payment_provider_events (created_at) WHERE processed_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS notifications_user_created_index ON notifications (user_id, created_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS notifications_user_type_status_index ON notifications (user_id, type, status)`,

		`CREATE INDEX IF NOT EXISTS audit_logs_action_created_index ON audit_logs (action, created_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS audit_logs_action_trgm_index ON audit_logs USING gin (action gin_trgm_ops)`,

		`CREATE INDEX IF NOT EXISTS settlement_lines_report_id_index ON settlement_lines (report_id)`,
		`CREATE INDEX IF NOT EXISTS settlement_lines_provider_reference_index ON settlement_lines (provider_reference)`,

		`CREATE INDEX IF NOT EXISTS reconciliation_runs_status_started_index ON reconciliation_runs (status, started_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS reconciliation_runs_report_id_index ON reconciliation_runs (report_id)`,
		`CREATE INDEX IF NOT EXISTS reconciliation_discrepancies_run_id_index ON reconciliation_discrepancies (run_id)`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
