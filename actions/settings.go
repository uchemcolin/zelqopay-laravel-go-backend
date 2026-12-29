// Settings reads transfer and withdrawal limits from the database with safe defaults.
package actions

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Setting keys. Money limits are stored in kobo. Funding TTL is seconds.
const (
	SettingUnverifiedFundingLimit = "unverified_funding_limit_kobo"
	SettingTransferMax            = "transfer_max_kobo"
	SettingWithdrawalMax          = "withdrawal_max_kobo"
	SettingFundingTTL             = "funding_ttl_seconds"
)

// SettingInt reads an integer setting, or returns fallback when the row or value is missing.
func SettingInt(ctx context.Context, key string, fallback int64) int64 {
	setting, err := model.Query[models.AppSetting]().WhereEq("key", key).First(ctx)
	if err != nil {
		return fallback
	}
	if raw, ok := setting.Value.V["value"]; ok {
		switch v := raw.(type) {
		case float64:
			return int64(v)
		case int64:
			return v
		case json.Number:
			n, _ := v.Int64()
			return n
		}
	}
	return fallback
}

// EnsureSettings inserts default kobo limits and funding TTL when they are missing.
func EnsureSettings(ctx context.Context) error {
	defaults := map[string]int64{
		SettingUnverifiedFundingLimit: 5_000_000,
		SettingTransferMax:            100_000_000,
		SettingWithdrawalMax:          50_000_000,
		SettingFundingTTL:             1800,
	}

	for key, value := range defaults {
		_, err := model.Query[models.AppSetting]().WhereEq("key", key).First(ctx)
		if err == nil {
			continue
		}
		setting := models.AppSetting{
			Key:   key,
			Value: db.JSON[map[string]any]{V: map[string]any{"value": value}},
		}
		if err := model.Create(ctx, &setting); err != nil && !db.IsUniqueViolation(err) {
			return err
		}
	}

	return nil
}
