// Package admin lists users and money movement, reviews KYC, reverses or
// retries transactions, and runs reconciliation.
//
// Flow: every route sits under /api/v1/admin and requires a bearer token
// plus RequireAdmin. List endpoints paginate with a default of 15 and a
// cap of 50. Reverse and KYC review write audit rows with before and after
// state.
//
// Constraints: a valid user token is not enough. RequireAdmin on the route
// group returns 403 for non-admin callers. Date filters on most lists
// accept YYYY-MM-DD; audit logs accept date-only values only.
//
// Failure cases: 401 without a valid token; 403 for a non-admin token;
// 404 for an unknown transaction, submission, or run id; 422 for invalid
// user_id, report_id, missing reversal reason, or a transaction that
// cannot be reversed or retried; 409 when a transaction is already reversed.
package admin

import (
	"time"

	"uuid"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

// ListQuery is the shared query string for admin list endpoints. Each
// handler reads only the fields it needs. PerPage and Limit control page
// size; PerPage wins when both are set.
type ListQuery struct {
	UserID  string `json:"user_id"`
	Status  string `json:"status"`
	Type    string `json:"type"`
	From    string `json:"from"`
	To      string `json:"to"`
	Search  string `json:"q"`
	Role    string `json:"role"`
	KYC     string `json:"kyc_status"`
	Action  string `json:"action"`
	PerPage int    `json:"per_page"`
	Limit   int    `json:"limit"`
}

// Transactions paginates every transaction, optionally filtered by user,
// status, type, reference search, and date range. Success is 200. An
// unparseable user_id returns 422. Non-admin callers never reach this
// handler; the route group returns 403 first.
func Transactions(r *web.Request) *web.Response {
	query, err := r.Query[ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.Transaction]().OrderByDesc("created_at").OrderByDesc("id")
	if query.UserID != "" {
		id, err := uuid.Parse(query.UserID)
		if err != nil {
			return web.Fail(support.Unprocessable("invalid user_id"))
		}
		// Match either side of a transfer so admin search by user is complete.
		q = q.WhereGroup(func(inner *model.Builder[models.Transaction]) *model.Builder[models.Transaction] {
			return inner.WhereEq("initiator_user_id", id).OrWhereEq("counterparty_user_id", id)
		})
	}
	if query.Status != "" {
		q = q.WhereEq("status", query.Status)
	}
	if query.Type != "" {
		q = q.WhereEq("type", query.Type)
	}
	if query.Search != "" {
		q = q.WhereContains("reference", query.Search)
	}
	if query.From != "" {
		if from, err := time.Parse("2006-01-02", query.From); err == nil {
			q = q.WhereGe("created_at", from)
		} else if from, err := time.Parse(time.RFC3339, query.From); err == nil {
			q = q.WhereGe("created_at", from)
		}
	}
	if query.To != "" {
		if to, err := time.Parse("2006-01-02", query.To); err == nil {
			q = q.WhereLe("created_at", to.Add(24*time.Hour-time.Nanosecond))
		} else if to, err := time.Parse(time.RFC3339, query.To); err == nil {
			q = q.WhereLe("created_at", to)
		}
	}

	page, err := q.Paginate(r, r.Page(support.PageSize(query.PerPage, query.Limit, 15)))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page)
}

// ShowTransaction returns one transaction and its ledger entries. An
// unparseable or unknown id returns 404.
func ShowTransaction(r *web.Request) *web.Response {
	id, err := uuid.Parse(r.PathValue("transaction"))
	if err != nil {
		return web.Fail(support.NotFound("transaction not found"))
	}
	tx, err := model.Find[models.Transaction](r, id)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := model.Query[models.LedgerEntry]().WhereEq("transaction_id", tx.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"transaction": tx, "ledger_entries": entries})
}

// ReverseForm is the JSON body for POST /api/v1/admin/transactions/{id}/reverse.
// Reason is required and capped at 500 characters.
type ReverseForm struct {
	Reason string `json:"reason"`
}

// Rules requires a reversal reason of at most 500 characters.
func (f *ReverseForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(500)))
}

// Reverse posts opposite ledger entries and returns 200 with the reversal
// transaction. Unknown id returns 404. Missing reason, reversing a
// reversal, or a transaction with no ledger entries returns 422. An
// already-reversed transaction returns 409.
func Reverse(r *web.Request) *web.Response {
	form, err := r.Validate[ReverseForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := uuid.Parse(r.PathValue("transaction"))
	if err != nil {
		return web.Fail(support.NotFound("transaction not found"))
	}
	reversal, err := actions.ReverseTransaction(r, *r.User[models.User](), id, form.Reason)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(reversal)
}

// Retry re-runs a pending or failed funding credit, or queues a withdrawal
// retry. Success is 200 with the current transaction. Unknown id returns
// 404. Transfers and other types that cannot be retried return 422.
func Retry(r *web.Request) *web.Response {
	id, err := uuid.Parse(r.PathValue("transaction"))
	if err != nil {
		return web.Fail(support.NotFound("transaction not found"))
	}
	tx, err := actions.RetryTransaction(r, *r.User[models.User](), id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(tx)
}

// KYCIndex paginates KYC submissions, optionally filtered by status and
// document type. Success is 200.
func KYCIndex(r *web.Request) *web.Response {
	query, err := r.Query[ListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.KYCSubmission]().OrderByDesc("created_at").OrderByDesc("id")
	if query.Status != "" {
		q = q.WhereEq("status", query.Status)
	}
	if query.Type != "" {
		q = q.WhereEq("document_type", query.Type)
	}
	page, err := q.Paginate(r, r.Page(support.PageSize(query.PerPage, query.Limit, 15)))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page)
}

// ReviewForm is the JSON body for POST /api/v1/admin/kyc/{submission}/review.
// Approve true marks the user verified; false rejects. Reason is optional
// and stored on the submission.
type ReviewForm struct {
	Approve bool   `json:"approve"`
	Reason  string `json:"reason"`
}

// ReviewKYC approves or rejects a pending submission and returns 200 with
// the updated row. Unknown id returns 404. A submission that is not
// pending returns 422.
func ReviewKYC(r *web.Request) *web.Response {
	form, err := r.Bind[ReviewForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := uuid.Parse(r.PathValue("submission"))
	if err != nil {
		return web.Fail(support.NotFound("submission not found"))
	}
	submission, err := actions.ReviewKYC(r, *r.User[models.User](), id, form.Approve, form.Reason)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(submission)
}

// AuditLogs paginates admin and system audit rows. Action is an exact
// filter; q is a contains match on action. Date filters accept YYYY-MM-DD
// only. Success is 200.
func AuditLogs(r *web.Request) *web.Response {
	query, err := r.Query[ListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.AuditLog]().OrderByDesc("created_at").OrderByDesc("id")
	if query.Action != "" {
		q = q.WhereEq("action", query.Action)
	}
	if query.Search != "" {
		q = q.WhereContains("action", query.Search)
	}
	if query.From != "" {
		if from, err := time.Parse("2006-01-02", query.From); err == nil {
			q = q.WhereGe("created_at", from)
		}
	}
	if query.To != "" {
		if to, err := time.Parse("2006-01-02", query.To); err == nil {
			q = q.WhereLe("created_at", to.Add(24*time.Hour-time.Nanosecond))
		}
	}
	page, err := q.Paginate(r, r.Page(support.PageSize(query.PerPage, query.Limit, 15)))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page)
}

// SettlementForm is the JSON body for POST /api/v1/admin/settlements.
// ReportDate is YYYY-MM-DD; an unparseable value falls back to today UTC.
// Source defaults to "manual". Lines are provider reference, amount, and
// status rows from a Paystack settlement file.
type SettlementForm struct {
	ReportDate string `json:"report_date"`
	Source     string `json:"source"`
	Lines      []struct {
		ProviderReference string `json:"provider_reference"`
		AmountKobo        int64  `json:"amount_kobo"`
		Status            string `json:"status"`
	} `json:"lines"`
}

// IngestSettlement stores a settlement report and its lines and returns
// 201. Re-ingesting the same provider, date, and source returns the
// existing report instead of duplicating it.
func IngestSettlement(r *web.Request) *web.Response {
	form, err := r.Bind[SettlementForm]()
	if err != nil {
		return web.Fail(err)
	}
	day, err := time.Parse("2006-01-02", form.ReportDate)
	if err != nil {
		day = time.Now().UTC()
	}
	source := form.Source
	if source == "" {
		source = "manual"
	}
	lines := make([]actions.SettlementInput, 0, len(form.Lines))
	for _, line := range form.Lines {
		lines = append(lines, actions.SettlementInput{
			ProviderReference: line.ProviderReference,
			AmountKobo:        line.AmountKobo,
			Status:            line.Status,
		})
	}
	report, err := actions.IngestSettlement(r, day, source, lines)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(report)
}

// ReconcileForm is the JSON body for POST /api/v1/admin/reconciliation.
// ReportID is optional; when set, matching runs against that settlement.
type ReconcileForm struct {
	ReportID string `json:"report_id"`
}

// Reconcile starts an admin-triggered reconciliation run and returns 200
// with the run. An unparseable report_id returns 422. Omitting report_id
// still creates a run, but settlement matching only happens when a report
// is supplied.
func Reconcile(r *web.Request) *web.Response {
	form, err := r.Bind[ReconcileForm]()
	if err != nil {
		return web.Fail(err)
	}
	var reportID *uuid.UUID
	if form.ReportID != "" {
		id, err := uuid.Parse(form.ReportID)
		if err != nil {
			return web.Fail(support.Unprocessable("invalid report_id"))
		}
		reportID = &id
	}
	admin := r.User[models.User]()
	run, err := actions.RunReconciliation(r, "admin", &admin.ID, reportID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(run)
}

// ReconciliationRuns paginates past reconciliation runs, optionally
// filtered by status. Success is 200.
func ReconciliationRuns(r *web.Request) *web.Response {
	query, err := r.Query[ListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.ReconciliationRun]().OrderByDesc("started_at").OrderByDesc("id")
	if query.Status != "" {
		q = q.WhereEq("status", query.Status)
	}
	page, err := q.Paginate(r, r.Page(support.PageSize(query.PerPage, query.Limit, 15)))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page)
}

// Discrepancies lists mismatch rows for one reconciliation run. An
// unparseable run id returns 404. Success is 200 with the full list, not
// a page envelope.
func Discrepancies(r *web.Request) *web.Response {
	id, err := uuid.Parse(r.PathValue("run"))
	if err != nil {
		return web.Fail(support.NotFound("run not found"))
	}
	rows, err := model.Query[models.ReconciliationDiscrepancy]().WhereEq("run_id", id).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(rows)
}

// Users paginates accounts for the admin directory. Search matches name,
// email, or phone. Role, kyc_status, and status are exact filters.
// Success is 200. Non-admin callers receive 403 from the route group.
func Users(r *web.Request) *web.Response {
	query, err := r.Query[ListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.User]().OrderByDesc("created_at").OrderByDesc("id")
	if query.Search != "" {
		term := "%" + query.Search + "%"
		q = q.WhereGroup(func(inner *model.Builder[models.User]) *model.Builder[models.User] {
			return inner.WhereLike("firstname", term, false).
				OrWhereLike("middlename", term, false).
				OrWhereLike("lastname", term, false).
				OrWhereLike("email", term, false).
				OrWhereLike("phone", term, false)
		})
	}
	if query.Role != "" {
		q = q.WhereEq("role", query.Role)
	}
	if query.KYC != "" {
		q = q.WhereEq("kyc_status", query.KYC)
	}
	if query.Status != "" {
		q = q.WhereEq("status", query.Status)
	}
	page, err := q.Paginate(r, r.Page(support.PageSize(query.PerPage, query.Limit, 15)))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page)
}
