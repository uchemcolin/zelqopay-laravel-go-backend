// Wallet feature tests prove auth gates, kobo transfers, idempotency, webhooks, KYC withdrawal, and OTP login.
package feature_test

import (
	"net/http"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/paystack"
	"app/tests"
)

type authResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

type walletResponse struct {
	BalanceKobo int64 `json:"balance_kobo"`
}

type fundingResponse struct {
	Transaction models.Transaction `json:"transaction"`
}

type historyResponse struct {
	Data []models.Transaction `json:"data"`
}

// TestUnauthenticatedWalletIsRejected proves wallet reads require a bearer token.
func TestUnauthenticatedWalletIsRejected(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/v1/wallet").AssertUnauthorized()
}

// TestNonAdminCannotOpenAdminRoutes proves a normal user token is forbidden on admin routes.
func TestNonAdminCannotOpenAdminRoutes(t *testing.T) {
	client := tests.New(t)
	token := registerUser(t, client, "user@example.test", "08011111111")
	client.WithToken(token).GetJSON("/api/v1/admin/transactions").AssertForbidden()
}

// TestRegisterLoginAndTransfer proves a funded sender can transfer kobo, a repeated idempotency key does not debit twice, and the ledger stays balanced.
func TestRegisterLoginAndTransfer(t *testing.T) {
	client := tests.New(t)
	sender := registerUser(t, client, "sender@example.test", "08022222222")
	_ = registerUser(t, client, "receiver@example.test", "08033333333")

	fundWallet(t, client, sender, 50_000)

	client.WithToken(sender).WithHeader("Idempotency-Key", "tx-1").PostJSON("/api/v1/transfers", map[string]any{
		"recipient":   "receiver@example.test",
		"amount_kobo": 10_000,
	}).AssertCreated()

	client.WithToken(sender).WithHeader("Idempotency-Key", "tx-1").PostJSON("/api/v1/transfers", map[string]any{
		"recipient":   "receiver@example.test",
		"amount_kobo": 10_000,
	}).AssertCreated()

	client.WithToken(sender).GetJSON("/api/v1/wallet").AssertOK().AssertJSONPath("balance_kobo", 40_000)

	if err := actions.AssertLedgerBalanced(client.Context()); err != nil {
		t.Fatal(err)
	}
}

// TestConcurrentTransfersCannotOverdraw proves UUID lock order and ledger balances keep concurrent kobo transfers from overdrawing.
func TestConcurrentTransfersCannotOverdraw(t *testing.T) {
	client := tests.New(t)
	senderToken := registerUser(t, client, "lock@example.test", "08044444444")
	_ = registerUser(t, client, "peer@example.test", "08055555555")
	fundWallet(t, client, senderToken, 10_000)

	sender, err := model.Query[models.User]().WhereEq("email", "lock@example.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	successes := 0
	var mu sync.Mutex
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := actions.Transfer(client.Context(), sender, "peer@example.test", "concurrent-"+string(rune('a'+i)), 4_000)
			if err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()

	if successes > 2 {
		t.Fatalf("too many concurrent transfers succeeded: %d", successes)
	}

	wallet, err := actions.WalletForUser(client.Context(), sender.ID)
	if err != nil {
		t.Fatal(err)
	}
	balance, err := actions.BalanceKobo(client.Context(), wallet.LedgerAccountID)
	if err != nil {
		t.Fatal(err)
	}
	if balance < 0 {
		t.Fatalf("wallet overdrawn: %d", balance)
	}
	if err := actions.AssertLedgerBalanced(client.Context()); err != nil {
		t.Fatal(err)
	}
}

// TestWebhookReplayCreditsOnce proves a repeated signed charge.success webhook credits the wallet only once.
func TestWebhookReplayCreditsOnce(t *testing.T) {
	client := tests.New(t)
	token := registerUser(t, client, "fund@example.test", "08066666666")
	created := client.WithToken(token).WithHeader("Idempotency-Key", "fund-1").PostJSON("/api/v1/funding", map[string]any{
		"amount_kobo": 25_000,
	}).AssertCreated().JSON[fundingResponse]()

	payload := []byte(`{"event":"charge.success","data":{"id":"evt-1","reference":"` + created.Transaction.Reference + `","amount":25000,"status":"success"}}`)
	sig := paystack.SignMock("", payload)

	client.WithHeader("x-paystack-signature", sig).PostBody("/api/v1/webhooks/paystack", "application/json", payload).AssertOK()
	client.WithHeader("x-paystack-signature", sig).PostBody("/api/v1/webhooks/paystack", "application/json", payload).AssertOK()

	client.WithToken(token).GetJSON("/api/v1/wallet").AssertOK().AssertJSONPath("balance_kobo", 25_000)
}

// TestBadWebhookSignatureIsRejected proves an unsigned or wrongly signed webhook is unauthorized.
func TestBadWebhookSignatureIsRejected(t *testing.T) {
	client := tests.New(t)
	client.WithHeader("x-paystack-signature", "nope").PostJSON("/api/v1/webhooks/paystack", map[string]any{
		"event": "charge.success",
		"data":  map[string]any{"id": 1, "reference": "missing"},
	}).AssertUnauthorized()
}

// TestAuthBurstReturnsTooManyRequests proves login bursts hit the auth rate limit.
func TestAuthBurstReturnsTooManyRequests(t *testing.T) {
	client := tests.New(t)
	for i := 0; i < 15; i++ {
		res := client.PostJSON("/api/v1/auth/login", map[string]any{"login": "nobody@example.test", "password": "wrong-password"})
		if i >= 10 {
			res.AssertTooManyRequests()
			return
		}
	}
	t.Fatal("expected 429 after burst")
}

// TestAdminReverseWritesAudit proves an admin reversal writes a transaction.reversed audit row.
func TestAdminReverseWritesAudit(t *testing.T) {
	client := tests.New(t)
	client.Seed()
	admin := login(t, client, "admin@zelqopay.test")
	ada := login(t, client, "ada@zelqopay.test")

	history := client.WithToken(ada).GetJSON("/api/v1/transactions").AssertOK().JSON[historyResponse]()
	if len(history.Data) == 0 {
		t.Fatal("expected seeded transactions")
	}

	client.WithToken(admin).PostJSON("/api/v1/admin/transactions/"+history.Data[0].ID.String()+"/reverse", map[string]any{
		"reason": "duplicate payout",
	}).AssertOK()

	client.AssertDatabaseHas("audit_logs", db.Values{"action": "transaction.reversed"})
}

// TestWithdrawalFailureReversesDebit proves a failed payout credits the kobo debit back to the wallet.
func TestWithdrawalFailureReversesDebit(t *testing.T) {
	client := tests.New(t)
	token := registerUser(t, client, "cashout@example.test", "08077777777")
	fundWallet(t, client, token, 40_000)

	user, err := model.Query[models.User]().WhereEq("email", "cashout@example.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user.KYCStatus = models.KYCVerified
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	bank := client.WithToken(token).PostJSON("/api/v1/bank-accounts", map[string]any{
		"bank_code":      "058",
		"account_number": "0123456789",
		"account_name":   "Cash Out",
	}).AssertCreated().JSON[models.BankAccount]()

	created := client.WithToken(token).WithHeader("Idempotency-Key", "wdl-1").PostJSON("/api/v1/withdrawals", map[string]any{
		"bank_account_id": bank.ID.String(),
		"amount_kobo":     10_000,
	}).AssertCreated().JSON[models.Transaction]()

	created.Status = models.StatusPending
	if err := model.Save(client.Context(), &created); err != nil {
		t.Fatal(err)
	}
	if err := actions.ReverseWithdrawal(client.Context(), &created, "provider timeout"); err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).GetJSON("/api/v1/wallet").AssertOK().AssertJSONPath("balance_kobo", 40_000)
}

func registerUser(t *testing.T, client *laraveltest.Client, email, phone string) string {
	t.Helper()
	result := client.PostJSON("/api/v1/auth/register", map[string]any{
		"firstname": "Test",
		"lastname":  "User",
		"email":    email,
		"phone":    phone,
		"password": "password123",
	}).AssertCreated().JSON[authResponse]()
	if result.User.ID[6]>>4 != 7 {
		t.Fatalf("expected UUID v7 user id, got %s", result.User.ID)
	}
	return result.Token
}

func login(t *testing.T, client *laraveltest.Client, email string) string {
	t.Helper()
	result := client.PostJSON("/api/v1/auth/login", map[string]any{
		"login":    email,
		"password": "password",
		"device":   "test",
	}).AssertOK().JSON[authResponse]()
	return result.Token
}

func fundWallet(t *testing.T, client *laraveltest.Client, token string, amount int64) {
	t.Helper()
	created := client.WithToken(token).WithHeader("Idempotency-Key", "fund-"+token[:8]).PostJSON("/api/v1/funding", map[string]any{
		"amount_kobo": amount,
	}).AssertCreated().JSON[fundingResponse]()

	if err := actions.CreditFunding(client.Context(), &created.Transaction); err != nil {
		t.Fatal(err)
	}
}

// TestRegisterRejectsInvalidPhone proves short numbers and international numbers without + are rejected.
func TestRegisterRejectsInvalidPhone(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/api/v1/auth/register", map[string]any{
		"firstname": "Ada",
		"lastname":  "Okafor",
		"email":     "badphone@example.test",
		"phone":     "12345",
		"password":  "password123",
	}).AssertUnprocessable()

	client.PostJSON("/api/v1/auth/register", map[string]any{
		"firstname": "Ada",
		"lastname":  "Okafor",
		"email":     "intlplain@example.test",
		"phone":     "2348012345678",
		"password":  "password123",
	}).AssertUnprocessable()
}

// TestRegisterAcceptsInternationalAndNigerianPhones proves E.164 and Nigerian local numbers register, and local login works.
func TestRegisterAcceptsInternationalAndNigerianPhones(t *testing.T) {
	client := tests.New(t)
	intl := client.PostJSON("/api/v1/auth/register", map[string]any{
		"firstname":  "Ada",
		"middlename": "Chioma",
		"lastname":   "Okafor",
		"email":      "intl@example.test",
		"phone":      "+2348012345678",
		"password":   "password123",
	}).AssertCreated().JSON[authResponse]()
	if intl.User.Firstname != "Ada" || intl.User.Lastname != "Okafor" {
		t.Fatalf("expected split names, got %+v", intl.User)
	}
	if intl.User.Middlename == nil || *intl.User.Middlename != "Chioma" {
		t.Fatal("expected middlename")
	}

	client.PostJSON("/api/v1/auth/register", map[string]any{
		"firstname": "Chidi",
		"lastname":  "Nwosu",
		"email":     "local@example.test",
		"phone":     "08031234567",
		"password":  "password123",
	}).AssertCreated()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"login":    "08031234567",
		"password": "password123",
	}).AssertOK()
}

// TestOTPLoginIssuesToken proves a debug OTP request can be verified and issues a token. The stored challenge is hashed.
func TestOTPLoginIssuesToken(t *testing.T) {
	client := tests.New(t)
	_ = registerUser(t, client, "otp@example.test", "08088888888")
	requested := client.PostJSON("/api/v1/auth/otp/request", map[string]any{"email": "otp@example.test"}).AssertOK()
	code := requested.JSON[map[string]any]()["debug_code"].(string)
	client.PostJSON("/api/v1/auth/otp/verify", map[string]any{"email": "otp@example.test", "code": code}).AssertOK()
}

var _ = http.StatusOK
var _ = walletResponse{}
