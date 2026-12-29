// Withdrawal handlers store Nigerian bank accounts and start payouts. Failed payouts reverse the wallet debit.
package withdrawals

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

type BankForm struct {
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
}

func (f *BankForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BankCode, rule.Required),
		rule.Field(&f.AccountNumber, rule.Required, rule.Size(10)),
		rule.Field(&f.AccountName, rule.Required),
	)
}

type WithdrawForm struct {
	BankAccountID string `json:"bank_account_id"`
	AmountKobo    int64  `json:"amount_kobo"`
}

func (f *WithdrawForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BankAccountID, rule.Required),
		rule.Field(&f.AmountKobo, rule.Required, rule.Min(1)),
	)
}

func StoreBank(r *web.Request) *web.Response {
	form, err := r.Validate[BankForm]()
	if err != nil {
		return web.Fail(err)
	}
	account, err := actions.SaveBankAccount(r, *r.User[models.User](), form.BankCode, form.AccountNumber, form.AccountName)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(account)
}

func Banks(r *web.Request) *web.Response {
	user := r.User[models.User]()
	rows, err := model.Query[models.BankAccount]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(rows)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[WithdrawForm]()
	if err != nil {
		return web.Fail(err)
	}
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		return web.Fail(support.Unprocessable("Idempotency-Key header is required"))
	}
	tx, err := actions.Withdraw(r, *r.User[models.User](), form.BankAccountID, form.AmountKobo, key)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(tx)
}
