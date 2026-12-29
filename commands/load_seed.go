// LoadSeed creates verified load-test users and funds their wallets in kobo.
package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/support"
)

// LoadSeed ensures N verified users exist and each wallet has an opening credit.
type LoadSeed struct {
	users  int
	amount int64
}

// Name returns the console command name.
func (*LoadSeed) Name() string { return "load:seed" }

// Description returns the console command help text.
func (*LoadSeed) Description() string {
	return "Create verified load-test users with funded wallets"
}

// Flags registers --users and --amount. Amount is kobo.
func (c *LoadSeed) Flags(flags *flag.FlagSet) {
	flags.IntVar(&c.users, "users", 2000, "Number of load-test users to ensure")
	flags.Int64Var(&c.amount, "amount", 100_000_00, "Opening wallet credit in kobo")
}

// Run boots ledger accounts, then creates or reuses load-test users and funds them.
func (c *LoadSeed) Run(ctx context.Context, console *console.Console) error {
	if err := actions.Boot(ctx); err != nil {
		return err
	}
	if c.users < 2 {
		return fmt.Errorf("need at least 2 users")
	}

	hashed, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	created := 0
	for i := 1; i <= c.users; i++ {
		email := fmt.Sprintf("load%04d@zelqopay.test", i)
		phone := fmt.Sprintf("0801%07d", i)
		user, err := ensureLoadUser(ctx, email, phone, hashed)
		if err != nil {
			return fmt.Errorf("%s: %w", email, err)
		}
		if err := fundLoadUser(ctx, user, c.amount, fmt.Sprintf("load-seed-%04d", i)); err != nil {
			return fmt.Errorf("fund %s: %w", email, err)
		}
		created++
		if i%100 == 0 {
			console.Line(fmt.Sprintf("seeded %d / %d", i, c.users))
		}
	}

	console.Successf("Ready %d load-test users.", created)
	return nil
}

func ensureLoadUser(ctx context.Context, email, phone, hashed string) (models.User, error) {
	existing, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err == nil {
		return existing, nil
	}

	normalized, err := support.NormalizePhone(phone)
	if err != nil {
		return models.User{}, err
	}
	now := date.Now(ctx)
	user := models.User{
		Firstname:       "Load",
		Lastname:        "User",
		Email:           &email,
		Phone:           &normalized,
		EmailVerifiedAt: &now,
		Password:        hashed,
		Role:            models.RoleUser,
		KYCStatus:       models.KYCVerified,
		Status:          models.StatusActive,
	}
	if err := model.Create(ctx, &user); err != nil {
		return models.User{}, err
	}
	if _, err := actions.CreateWalletForUser(ctx, &user); err != nil {
		return models.User{}, err
	}
	return user, nil
}

func fundLoadUser(ctx context.Context, user models.User, amount int64, key string) error {
	// Idempotency replay: a repeated load-seed key reuses the original funding row.
	if existing, err := model.Query[models.Transaction]().WhereEq("idempotency_key", key).First(ctx); err == nil {
		if existing.Status == models.StatusSuccess {
			return nil
		}
		return actions.CreditFunding(ctx, &existing)
	}
	if _, err := actions.InitiateFunding(ctx, user, amount, key); err != nil {
		return err
	}
	tx, err := model.Query[models.Transaction]().WhereEq("idempotency_key", key).First(ctx)
	if err != nil {
		return err
	}
	return actions.CreditFunding(ctx, &tx)
}
