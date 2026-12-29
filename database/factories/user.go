// User factory builds unverified wallet users. States cover email, KYC, and admin.
package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User builds a default unverified user with a unique email and hashed password.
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

// Unverified clears email_verified_at.
func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

// Verified marks KYC as verified.
func Verified(_ *factory.Faker, user *models.User) {
	user.KYCStatus = models.KYCVerified
}

// Admin sets the admin role and verified KYC.
func Admin(_ *factory.Faker, user *models.User) {
	user.Role = models.RoleAdmin
	user.KYCStatus = models.KYCVerified
}
