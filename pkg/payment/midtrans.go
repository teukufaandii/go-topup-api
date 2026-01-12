package payment

import (
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// Core API URLs (Untuk Check Status, Cancel, Expire, Charge Core API)
	coreProductionURL = "https://api.midtrans.com"
	coreSandboxURL    = "https://api.sandbox.midtrans.com"

	// Snap API URLs (Untuk Create Transaction / Get Token)
	snapProductionURL = "https://app.midtrans.com/snap/v1"
	snapSandboxURL    = "https://app.sandbox.midtrans.com/snap/v1"
)

type MidtransGateway struct {
	serverKey    string
	clientKey    string
	merchantID   string
	isProduction bool
	coreURL      string // Base URL untuk Core API
	snapURL      string // Base URL untuk Snap API
	httpClient   *http.Client
}

func NewMidtransGateway(serverKey, clientKey, merchantID string, isProduction bool) *MidtransGateway {
	coreURL := coreSandboxURL
	snapURL := snapSandboxURL

	if isProduction {
		coreURL = coreProductionURL
		snapURL = snapProductionURL
	}

	return &MidtransGateway{
		serverKey:    serverKey,
		clientKey:    clientKey,
		merchantID:   merchantID,
		isProduction: isProduction,
		coreURL:      coreURL,
		snapURL:      snapURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreatePayment menggunakan Snap API
func (g *MidtransGateway) CreatePayment(ctx context.Context, req CreatePaymentRequest) (*CreatePaymentResponse, error) {
	// Prepare Snap request body
	itemDetails := make([]map[string]interface{}, len(req.ItemDetails))
	for i, item := range req.ItemDetails {
		itemDetails[i] = map[string]interface{}{
			"id":       item.ID,
			"name":     item.Name,
			"price":    int64(item.Price),
			"quantity": item.Quantity,
			"brand":    "TopUp Store",
			"category": "TopUp",
		}
	}

	body := map[string]interface{}{
		"transaction_details": map[string]interface{}{
			"order_id":     req.OrderID,
			"gross_amount": int64(req.GrossAmount),
		},
		"item_details": itemDetails,
		"customer_details": map[string]interface{}{
			"first_name": req.CustomerDetails.Name,
			"email":      req.CustomerDetails.Email,
			"phone":      req.CustomerDetails.Phone,
		},
		"credit_card": map[string]interface{}{
			"secure": true,
		},
		"callbacks": map[string]interface{}{
			"finish": req.CallbackURL,
		},
		"expiry": map[string]interface{}{
			"unit":     "minutes",
			"duration": int(req.ExpiryDuration.Minutes()),
		},
	}

	// Enable specific payment methods if specified
	if req.PaymentType != "" {
		body["enabled_payments"] = []string{req.PaymentType}
	}

	// Custom configurations per payment type
	switch req.PaymentType {
	case "gopay":
		body["gopay"] = map[string]interface{}{
			"enable_callback": true,
			"callback_url":    req.CallbackURL,
		}
	case "shopeepay":
		body["shopeepay"] = map[string]interface{}{
			"callback_url": req.CallbackURL,
		}
	}

	body["custom_field1"] = "transaction_source_api"

	jsonBody, _ := json.Marshal(body)

	// URL FIX: Menggunakan g.snapURL + "/transactions"
	// Output Sandbox: https://app.sandbox.midtrans.com/snap/v1/transactions
	fullURL := g.snapURL + "/transactions"

	httpReq, err := http.NewRequestWithContext(ctx, "POST", fullURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", "Basic "+g.getAuthHeader())

	resp, err := g.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	// Debugging: Print jika error
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("midtrans error: status %d, body: %s", resp.StatusCode, string(respBody))
	}

	var snapResp struct {
		Token         string   `json:"token"`
		RedirectURL   string   `json:"redirect_url"`
		ErrorMessages []string `json:"error_messages,omitempty"`
	}

	if err := json.Unmarshal(respBody, &snapResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &CreatePaymentResponse{
		OrderID:     req.OrderID,
		Token:       snapResp.Token,
		PaymentURL:  snapResp.RedirectURL,
		RedirectURL: snapResp.RedirectURL,
		GrossAmount: req.GrossAmount,
		ExpiryTime:  time.Now().Add(req.ExpiryDuration),
	}, nil
}

// CheckStatus checks the payment status from Midtrans Core API
func (g *MidtransGateway) CheckStatus(ctx context.Context, orderID string) (*PaymentStatus, error) {
	// URL FIX: Menggunakan g.coreURL + "/v2/{order_id}/status"
	// Output Sandbox: https://api.sandbox.midtrans.com/v2/{order_id}/status
	url := fmt.Sprintf("%s/v2/%s/status", g.coreURL, orderID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Basic "+g.getAuthHeader())

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("transaction not found")
	}

	var midtransResp struct {
		StatusCode        string `json:"status_code"`
		TransactionID     string `json:"transaction_id"`
		OrderID           string `json:"order_id"`
		GrossAmount       string `json:"gross_amount"`
		PaymentType       string `json:"payment_type"`
		TransactionTime   string `json:"transaction_time"`
		TransactionStatus string `json:"transaction_status"`
		FraudStatus       string `json:"fraud_status"`
		SettlementTime    string `json:"settlement_time,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&midtransResp); err != nil {
		return nil, err
	}

	status := &PaymentStatus{
		TransactionID:     midtransResp.TransactionID,
		OrderID:           midtransResp.OrderID,
		TransactionStatus: midtransResp.TransactionStatus,
		FraudStatus:       midtransResp.FraudStatus,
		PaymentType:       midtransResp.PaymentType,
	}

	if t, err := time.Parse("2006-01-02 15:04:05", midtransResp.TransactionTime); err == nil {
		status.TransactionTime = t
	}

	if midtransResp.SettlementTime != "" {
		if t, err := time.Parse("2006-01-02 15:04:05", midtransResp.SettlementTime); err == nil {
			status.SettlementTime = &t
		}
	}

	return status, nil
}

// CancelTransaction cancels a pending transaction
func (g *MidtransGateway) CancelTransaction(ctx context.Context, orderID string) error {
	url := fmt.Sprintf("%s/v2/%s/cancel", g.coreURL, orderID)

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Basic "+g.getAuthHeader())

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("cancel failed: %s", string(body))
	}

	return nil
}

// ExpireTransaction expires a pending transaction
func (g *MidtransGateway) ExpireTransaction(ctx context.Context, orderID string) error {
	url := fmt.Sprintf("%s/v2/%s/expire", g.coreURL, orderID)

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Basic "+g.getAuthHeader())

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("expire failed: %s", string(body))
	}

	return nil
}

// VerifyNotification verifies the notification signature from Midtrans
func (g *MidtransGateway) VerifyNotification(payload map[string]interface{}) bool {
	orderID, _ := payload["order_id"].(string)
	statusCode, _ := payload["status_code"].(string)
	grossAmount, _ := payload["gross_amount"].(string)
	signatureKey, _ := payload["signature_key"].(string)

	// Generate signature: SHA512(order_id + status_code + gross_amount + server_key)
	data := orderID + statusCode + grossAmount + g.serverKey
	hash := sha512.Sum512([]byte(data))
	expectedSignature := hex.EncodeToString(hash[:])

	return signatureKey == expectedSignature
}

func (g *MidtransGateway) getAuthHeader() string {
	return base64.StdEncoding.EncodeToString([]byte(g.serverKey + ":"))
}

// --- Helper untuk API yang tidak diimplementasikan ---
func (g *MidtransGateway) GetPaymentMethods(ctx context.Context) ([]PaymentMethod, error) {
	// Implementasi dummy atau fetch dari DB sendiri
	return []PaymentMethod{}, nil
}