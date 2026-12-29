// Paystack client initializes checkout and verifies webhook HMAC-SHA512. Mock mode signs with the local secret.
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

type Client struct {
	Secret  string
	BaseURL string
	Mock    bool
	AppURL  string
}

type InitResult struct {
	AuthorizationURL string
	Reference        string
	AccessCode       string
}

func (c *Client) Initialize(ctx context.Context, email string, amountKobo int64, reference, callback string) (InitResult, error) {
	if c.Mock {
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

func SignMock(secret string, raw []byte) string {
	if secret == "" {
		secret = "zelqo-mock-secret"
	}
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(raw)
	return hex.EncodeToString(mac.Sum(nil))
}
