// Package withdrawals stores Nigerian bank accounts and starts NGN payouts.
//
// Flow: POST /api/v1/bank-accounts saves a NUBAN and creates a Paystack
// transfer recipient. GET /api/v1/bank-accounts lists the caller's accounts.
// POST /api/v1/withdrawals debits the wallet into payout clearing and asks
// Paystack to pay the bank. A later provider failure reverses the debit.
//
// Constraints: withdrawals require verified KYC. Account numbers are 10
// digits. Idempotency-Key is required on payout. Amount is in kobo.
//
// Failure cases: 401 without a valid token; 403 when KYC is not verified;
// 422 when the key, amount, limit, bank account, or balance check fails.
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

// BankForm is the JSON body for POST /api/v1/bank-accounts.
// AccountNumber must be a 10-digit NUBAN. AccountName is the name sent to
// Paystack when creating the transfer recipient.
type BankForm struct {
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
}

// Rules requires bank_code, a 10-character account_number, and account_name.
func (f *BankForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BankCode, rule.Required),
		rule.Field(&f.AccountNumber, rule.Required, rule.Size(10)),
		rule.Field(&f.AccountName, rule.Required),
	)
}

// WithdrawForm is the JSON body for POST /api/v1/withdrawals.
// BankAccountID must belong to the caller. AmountKobo is the payout in kobo.
type WithdrawForm struct {
	BankAccountID string `json:"bank_account_id"`
	AmountKobo    int64  `json:"amount_kobo"`
}

// Rules requires bank_account_id and a positive amount_kobo.
func (f *WithdrawForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BankAccountID, rule.Required),
		rule.Field(&f.AmountKobo, rule.Required, rule.Min(1)),
	)
}

// StoreBank saves a bank account for the caller and returns 201. The full
// account number is stored encrypted; list responses expose last4 only.
// Validation failures return 422.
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

// Banks lists the caller's saved bank accounts. Success is 200. The query
// is scoped to the authenticated user id.
func Banks(r *web.Request) *web.Response {
	user := r.User[models.User]()
	rows, err := model.Query[models.BankAccount]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(rows)
}

// Store starts a payout and returns 201 with the pending withdrawal.
// Unverified users receive 403. Missing Idempotency-Key, an unknown bank
// account, insufficient funds, or an amount over the withdrawal limit
// return 422. Replaying the same key returns the original transaction.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[WithdrawForm]()
	if err != nil {
		return web.Fail(err)
	}
	// Idempotency-Key is required so a retried payout cannot debit twice.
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
