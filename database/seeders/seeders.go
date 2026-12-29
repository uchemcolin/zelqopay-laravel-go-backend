// Seeders create local admin and wallet users, then fund and transfer kobo for demos.
package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/support"
)

// All is the seeder list. The database seeder runs without model events.
var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if err := actions.Boot(ctx); err != nil {
		return err
	}

	admin, err := ensureUser(ctx, "Zelqo", "", "Admin", "admin@zelqopay.test", "08000000001", "password", models.RoleAdmin, models.KYCVerified)
	if err != nil {
		return err
	}
	ada, err := ensureUser(ctx, "Ada", "Chioma", "Okafor", "ada@zelqopay.test", "08000000002", "password", models.RoleUser, models.KYCVerified)
	if err != nil {
		return err
	}
	chidi, err := ensureUser(ctx, "Chidi", "", "Nwosu", "chidi@zelqopay.test", "08000000003", "password", models.RoleUser, models.KYCVerified)
	if err != nil {
		return err
	}
	_, err = ensureUser(ctx, "Bisi", "", "Ade", "bisi@zelqopay.test", "08000000004", "password", models.RoleUser, models.KYCUnverified)
	if err != nil {
		return err
	}

	_ = admin

	// Funding amounts are kobo. Idempotency keys make a re-seed reuse the same rows.
	if _, err := actions.InitiateFunding(ctx, ada, 250_000_00, "seed-ada-fund"); err != nil {
		return err
	}
	adaFund, err := model.Query[models.Transaction]().WhereEq("idempotency_key", "seed-ada-fund").First(ctx)
	if err != nil {
		return err
	}
	if err := actions.CreditFunding(ctx, &adaFund); err != nil {
		return err
	}

	if _, err := actions.InitiateFunding(ctx, chidi, 80_000_00, "seed-chidi-fund"); err != nil {
		return err
	}
	chidiFund, err := model.Query[models.Transaction]().WhereEq("idempotency_key", "seed-chidi-fund").First(ctx)
	if err != nil {
		return err
	}
	if err := actions.CreditFunding(ctx, &chidiFund); err != nil {
		return err
	}

	_, err = actions.Transfer(ctx, ada, "chidi@zelqopay.test", "seed-ada-chidi", 15_000_00)
	return err
}

func ensureUser(ctx context.Context, firstname, middlename, lastname, email, phone, password string, role models.Role, kyc models.KYCStatus) (models.User, error) {
	existing, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err == nil {
		normalized, normErr := support.NormalizePhone(phone)
		if normErr != nil {
			return models.User{}, normErr
		}
		existing.Firstname = firstname
		existing.Lastname = lastname
		existing.Phone = &normalized
		if middlename != "" {
			existing.Middlename = &middlename
		} else {
			existing.Middlename = nil
		}
		if saveErr := model.Save(ctx, &existing); saveErr != nil {
			return models.User{}, saveErr
		}
		return existing, nil
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}
	normalized, err := support.NormalizePhone(phone)
	if err != nil {
		return models.User{}, err
	}
	now := date.Now(ctx)
	user := models.User{
		Firstname:       firstname,
		Lastname:        lastname,
		Email:           &email,
		Phone:           &normalized,
		EmailVerifiedAt: &now,
		Password:        hashed,
		Role:            role,
		KYCStatus:       kyc,
		Status:          models.StatusActive,
	}
	if middlename != "" {
		user.Middlename = &middlename
	}
	if err := model.Create(ctx, &user); err != nil {
		return models.User{}, err
	}
	if _, err := actions.CreateWalletForUser(ctx, &user); err != nil {
		return models.User{}, err
	}
	return user, nil
}
