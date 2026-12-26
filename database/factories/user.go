package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	email := fake.Unique().Email()
	return models.User{
		Firstname:       fake.FirstName(),
		Lastname:        fake.LastName(),
		Email:           &email,
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
		Role:            models.RoleUser,
		KYCStatus:       models.KYCUnverified,
		Status:          models.StatusActive,
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func Verified(_ *factory.Faker, user *models.User) {
	user.KYCStatus = models.KYCVerified
}

func Admin(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleAdmin
	user.KYCStatus = models.KYCVerified
}
