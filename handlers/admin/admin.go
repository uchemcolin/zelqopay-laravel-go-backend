// Admin handlers list users and money movement, review KYC, reverse or retry transactions, and run reconciliation. RequireAdmin is enforced on the route group.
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

type ReverseForm struct {
	Reason string `json:"reason"`
}

func (f *ReverseForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(500)))
}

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

type ReviewForm struct {
	Approve bool   `json:"approve"`
	Reason  string `json:"reason"`
}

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

type SettlementForm struct {
	ReportDate string `json:"report_date"`
	Source     string `json:"source"`
	Lines      []struct {
		ProviderReference string `json:"provider_reference"`
		AmountKobo        int64  `json:"amount_kobo"`
		Status            string `json:"status"`
	} `json:"lines"`
}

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

type ReconcileForm struct {
	ReportID string `json:"report_id"`
}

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
