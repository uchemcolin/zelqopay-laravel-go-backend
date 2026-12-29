// Reconciliation matches settlement lines with one WHERE IN instead of one query per line.
package actions

import (
	"context"
	"time"

	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SettlementInput is one provider settlement line, with amount in kobo.
type SettlementInput struct {
	ProviderReference string
	AmountKobo        int64
	Status            string
}

// IngestSettlement stores a daily provider report. A duplicate provider/date/source returns the existing report.
func IngestSettlement(ctx context.Context, reportDate time.Time, source string, lines []SettlementInput) (*models.SettlementReport, error) {
	report := models.SettlementReport{
		Provider:   "paystack",
		ReportDate: reportDate,
		Source:     source,
		IngestedAt: date.Now(ctx),
	}
	if err := model.Create(ctx, &report); err != nil {
		if db.IsUniqueViolation(err) {
			existing, findErr := model.Query[models.SettlementReport]().
				WhereEq("provider", "paystack").
				WhereEq("report_date", reportDate).
				WhereEq("source", source).
				First(ctx)
			return &existing, findErr
		}
		return nil, err
	}

	for _, line := range lines {
		row := models.SettlementLine{
			ReportID:          report.ID,
			ProviderReference: line.ProviderReference,
			AmountKobo:        line.AmountKobo,
			Status:            line.Status,
		}
		if err := model.Create(ctx, &row); err != nil {
			return nil, err
		}
	}
	return &report, nil
}

// RunReconciliation matches settlement lines to transactions and checks the global ledger balance.
func RunReconciliation(ctx context.Context, trigger string, actor *uuid.UUID, reportID *uuid.UUID) (*models.ReconciliationRun, error) {
	if err := Boot(ctx); err != nil {
		return nil, err
	}

	run := models.ReconciliationRun{
		Trigger:     trigger,
		TriggeredBy: actor,
		ReportID:    reportID,
		Status:      "running",
		Summary:     db.JSON[map[string]any]{V: map[string]any{}},
		StartedAt:   date.Now(ctx),
	}
	if err := model.Create(ctx, &run); err != nil {
		return nil, err
	}

	matched, discrepancies := 0, 0

	if reportID != nil {
		report, err := model.Find[models.SettlementReport](ctx, *reportID)
		if err != nil {
			return nil, err
		}

		lines, err := model.Query[models.SettlementLine]().WhereEq("report_id", *reportID).Get(ctx)
		if err != nil {
			return nil, err
		}

		refs := make([]string, 0, len(lines))
		seen := map[string]models.SettlementLine{}
		for _, line := range lines {
			if prev, ok := seen[line.ProviderReference]; ok {
				_ = prev
				if err := addDiscrepancy(ctx, run.ID, "duplicate_credit", nil, &line.ProviderReference, nil, &line.AmountKobo, map[string]any{"reason": "duplicate settlement line"}); err != nil {
					return nil, err
				}
				discrepancies++
				continue
			}
			seen[line.ProviderReference] = line
			refs = append(refs, line.ProviderReference)
		}

		byRef := map[string]models.Transaction{}
		if len(refs) > 0 {
			// One WHERE IN for every provider reference on the report.
			matchedTxs, err := model.Query[models.Transaction]().WhereIn("provider_reference", refs).Get(ctx)
			if err != nil {
				return nil, err
			}
			for _, tx := range matchedTxs {
				if tx.ProviderReference != nil {
					byRef[*tx.ProviderReference] = tx
				}
			}
		}

		for _, line := range seen {
			tx, ok := byRef[line.ProviderReference]
			if !ok {
				if err := addDiscrepancy(ctx, run.ID, "unmatched_provider_reference", nil, &line.ProviderReference, nil, &line.AmountKobo, nil); err != nil {
					return nil, err
				}
				discrepancies++
				continue
			}
			// Amounts compared in kobo.
			if tx.AmountKobo != line.AmountKobo {
				if err := addDiscrepancy(ctx, run.ID, "amount_mismatch", &tx.ID, &line.ProviderReference, &tx.AmountKobo, &line.AmountKobo, nil); err != nil {
					return nil, err
				}
				discrepancies++
				continue
			}
			if tx.Type == models.TxFunding && tx.Status != models.StatusSuccess && line.Status == "success" {
				if err := addDiscrepancy(ctx, run.ID, "missing_credit", &tx.ID, &line.ProviderReference, &tx.AmountKobo, &line.AmountKobo, nil); err != nil {
					return nil, err
				}
				discrepancies++
				continue
			}
			matched++
		}

		dayStart := time.Date(report.ReportDate.Year(), report.ReportDate.Month(), report.ReportDate.Day(), 0, 0, 0, 0, time.UTC)
		funded, err := model.Query[models.Transaction]().
			WhereEq("type", models.TxFunding).
			WhereEq("status", models.StatusSuccess).
			WhereNotNull("provider_reference").
			WhereGe("created_at", dayStart).
			WhereLe("created_at", dayStart.Add(24*time.Hour-time.Nanosecond)).
			Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, tx := range funded {
			if tx.ProviderReference == nil {
				continue
			}
			if _, ok := seen[*tx.ProviderReference]; !ok {
				ref := *tx.ProviderReference
				if err := addDiscrepancy(ctx, run.ID, "unmatched_provider_reference", &tx.ID, &ref, &tx.AmountKobo, nil, map[string]any{"side": "internal"}); err != nil {
					return nil, err
				}
				discrepancies++
			}
		}
	}

	if err := AssertLedgerBalanced(ctx); err != nil {
		if err := addDiscrepancy(ctx, run.ID, "amount_mismatch", nil, nil, nil, nil, map[string]any{"ledger": err.Error()}); err != nil {
			return nil, err
		}
		discrepancies++
	}

	now := date.Now(ctx)
	run.Status = "completed"
	run.MatchedCount = matched
	run.DiscrepancyCount = discrepancies
	run.FinishedAt = &now
	run.Summary = db.JSON[map[string]any]{V: map[string]any{
		"matched":       matched,
		"discrepancies": discrepancies,
	}}
	if err := model.Save(ctx, &run); err != nil {
		return nil, err
	}
	return &run, nil
}

func addDiscrepancy(ctx context.Context, runID uuid.UUID, typ string, txID *uuid.UUID, ref *string, expected, actual *int64, details map[string]any) error {
	row := models.ReconciliationDiscrepancy{
		RunID:             runID,
		Type:              typ,
		TransactionID:     txID,
		ProviderReference: ref,
		ExpectedKobo:      expected,
		ActualKobo:        actual,
		Details:           db.JSON[map[string]any]{V: details},
	}
	return model.Create(ctx, &row)
}
