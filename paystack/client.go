// Package paystack talks to Paystack for checkout, transfer recipients,
// payouts, and webhook HMAC verification.
//
// Flow: Initialize opens a hosted checkout (or a local mock URL).
// CreateRecipient registers a NUBAN for later payouts. Transfer sends NGN
// from the Paystack balance. VerifySignature checks HMAC-SHA512 of the raw
// webhook body. SignMock produces the same digest for local checkout.
//
// Constraints: Mock mode skips the live HTTP API. Amounts are in kobo.
// Currency is always NGN. HMAC must be computed over the exact request
// bytes, not over re-encoded JSON.
//
// Failure cases: a non-2xx initialize or transfer returns an error to the
// caller. VerifySignature returns false when neither signature header
// matches; the webhook ingest path then responds 401.
package paystack

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/httpclient"
)

// Client holds Paystack mode flags and the signing key used for live API
// calls and HMAC checks. Mock skips the live API and points checkout at
// /api/v1/mock/checkout/{reference}. AppURL is the public origin used to
// build that mock URL.
type Client struct {
	Secret  string
	BaseURL string
	Mock    bool
	AppURL  string
}

// InitResult is the checkout handle returned by Initialize.
// AuthorizationURL is where the payer is sent. Reference is the provider
// reference stored on the funding transaction. AccessCode is Paystack's
// checkout access code, or a mock stand-in.
type InitResult struct {
	AuthorizationURL string
	Reference        string
	AccessCode       string
}

// Initialize starts a Paystack checkout for email and amountKobo.
// Success returns the authorization URL, reference, and access code.
// In mock mode it returns a local /api/v1/mock/checkout URL and does not
// call Paystack. A live HTTP error or non-2xx response is returned to the
// funding action, which marks the transaction failed.
func (c *Client) Initialize(ctx context.Context, email string, amountKobo int64, reference, callback string) (InitResult, error) {
	if c.Mock {
		// Mock checkout stays on this app so local funding can complete
		// without a live Paystack account.
		return InitResult{
			AuthorizationURL: strings.TrimRight(c.AppURL, "/") + "/api/v1/mock/checkout/" + reference,
			Reference:        reference,
			AccessCode:       "mock_" + reference,
		}, nil
	}

	res, err := httpclient.Token(c.Secret).JSON(map[string]any{
		"email":        email,
		"amount":       amountKobo,
		"reference":    reference,
		"callback_url": callback,
		"currency":     "NGN",
	}).Post(ctx, strings.TrimRight(c.BaseURL, "/")+"/transaction/initialize")
	if err != nil {
		return InitResult{}, err
	}
	if res.Status >= 300 {
		return InitResult{}, fmt.Errorf("paystack initialize failed: %s", res.Body)
	}

	var payload struct {
		Data struct {
			AuthorizationURL string `json:"authorization_url"`
			Reference        string `json:"reference"`
			AccessCode       string `json:"access_code"`
		} `json:"data"`
	}
	if err := json.Unmarshal(res.Body, &payload); err != nil {
		return InitResult{}, err
	}

	return InitResult{
		AuthorizationURL: payload.Data.AuthorizationURL,
		Reference:        payload.Data.Reference,
		AccessCode:       payload.Data.AccessCode,
	}, nil
}

// CreateRecipient registers a Nigerian bank account as a Paystack transfer
// recipient and returns the recipient code stored on the bank account.
// Mock mode returns a local code derived from the last four account digits
// and does not call Paystack.
func (c *Client) CreateRecipient(ctx context.Context, name, account, bank string) (string, error) {
	if c.Mock {
		return "RCP_MOCK_" + account[len(account)-4:], nil
	}

	res, err := httpclient.Token(c.Secret).JSON(map[string]any{
		"type":           "nuban",
		"name":           name,
		"account_number": account,
		"bank_code":      bank,
		"currency":       "NGN",
	}).Post(ctx, strings.TrimRight(c.BaseURL, "/")+"/transferrecipient")
	if err != nil {
		return "", err
	}

	var payload struct {
		Data struct {
			RecipientCode string `json:"recipient_code"`
		} `json:"data"`
	}
	if err := json.Unmarshal(res.Body, &payload); err != nil {
		return "", err
	}
	return payload.Data.RecipientCode, nil
}

// Transfer pays amount kobo to a Paystack recipient code using the given
// reference. Mock mode returns success without calling Paystack. A live
// non-2xx response is an error; the withdrawal job then reverses the
// wallet debit.
func (c *Client) Transfer(ctx context.Context, amount int64, recipient, reference, reason string) error {
	if c.Mock {
		return nil
	}

	res, err := httpclient.Token(c.Secret).JSON(map[string]any{
		"source":    "balance",
		"amount":    amount,
		"recipient": recipient,
		"reference": reference,
		"reason":    reason,
		"currency":  "NGN",
	}).Post(ctx, strings.TrimRight(c.BaseURL, "/")+"/transfer")
	if err != nil {
		return err
	}
	if res.Status >= 300 {
		return fmt.Errorf("paystack transfer failed: %s", res.Body)
	}
	return nil
}

// VerifySignature checks HMAC-SHA512 of the raw body. Paystack may send the
// signature in x-paystack-signature or as a v1= value in Paystack-Signature.
// Comparison is constant-time. An empty signing key falls back to the local
// mock key so development webhooks still verify. Returns false when neither
// header matches; ingest then responds 401.
func (c *Client) VerifySignature(raw []byte, paystackSignature, legacySignature string) bool {
	secret := c.Secret
	if secret == "" {
		secret = "zelqo-mock-secret"
	}

	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(raw)
	expected := hex.EncodeToString(mac.Sum(nil))

	if legacySignature != "" && hmac.Equal([]byte(expected), []byte(strings.ToLower(legacySignature))) {
		return true
	}
	if paystackSignature == "" {
		return false
	}

	for _, part := range strings.Split(paystackSignature, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "v1=") {
			sig := strings.TrimPrefix(part, "v1=")
			if i := strings.Index(sig, ":"); i >= 0 {
				sig = sig[i+1:]
			}
			if hmac.Equal([]byte(expected), []byte(strings.ToLower(sig))) {
				return true
			}
		}
	}

	return false
}

// SignMock returns the hex HMAC-SHA512 of raw using the signing key. Mock
// checkout and tests use this so the payload can pass VerifySignature. An
// empty key uses the same local fallback as VerifySignature.
func SignMock(secret string, raw []byte) string {
	if secret == "" {
		secret = "zelqo-mock-secret"
	}
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(raw)
	return hex.EncodeToString(mac.Sum(nil))
}
