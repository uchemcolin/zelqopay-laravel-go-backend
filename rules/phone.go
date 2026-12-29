// Phone is the request validation rule for E.164 and Nigerian local numbers.
package rules

import (
	"context"

	"go.laravel.com/validation"

	"app/support"
)

// Phone accepts an empty value, E.164, or a Nigerian local mobile number.
type Phone struct{}

// Validate fails the field when a non-empty phone is neither E.164 nor Nigerian local.
func (Phone) Validate(ctx context.Context, field validation.Field) error {
	value := field.String()
	if value == "" {
		return nil
	}
	if support.ValidPhone(value) {
		return nil
	}
	return field.Fail("The :attribute must be an international number starting with + or a Nigerian number without +.")
}
