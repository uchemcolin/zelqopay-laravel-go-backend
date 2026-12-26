package rules

import (
	"context"

	"go.laravel.com/validation"

	"app/support"
)

type Phone struct{}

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
