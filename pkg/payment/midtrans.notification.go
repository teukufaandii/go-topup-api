package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MidtransNotification struct {
	TransactionTime   string `json:"transaction_time"`
	TransactionStatus string `json:"transaction_status"`
	TransactionID     string `json:"transaction_id"`
	StatusMessage     string `json:"status_message"`
	StatusCode        string `json:"status_code"`
	SignatureKey      string `json:"signature_key"`
	SettlementTime    string `json:"settlement_time,omitempty"`
	PaymentType       string `json:"payment_type"`
	OrderID           string `json:"order_id"`
	MerchantID        string `json:"merchant_id"`
	GrossAmount       string `json:"gross_amount"`
	FraudStatus       string `json:"fraud_status"`
	Currency          string `json:"currency"`
}

func HandleMidtransNotification(
	c *gin.Context,
	gateway *MidtransGateway,
	onSuccess func(ctx context.Context, notification MidtransNotification) error,
	onFailed func(ctx context.Context, notification MidtransNotification) error,
	onPending func(ctx context.Context, notification MidtransNotification) error,
) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "invalid body"})
		return
	}

	// Parse notification
	var notification MidtransNotification
	if err := json.Unmarshal(body, &notification); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "invalid json"})
		return
	}

	// Verify signature
	payload := make(map[string]interface{})
	json.Unmarshal(body, &payload)

	if !gateway.VerifyNotification(payload) {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "invalid signature"})
		return
	}

	// Process based on transaction status
	ctx := c.Request.Context()

	switch notification.TransactionStatus {
	case "capture", "settlement":
		// Check fraud status for credit card
		if notification.FraudStatus == "accept" || notification.FraudStatus == "" {
			if err := onSuccess(ctx, notification); err != nil {
				fmt.Printf("Error processing success: %v\n", err)
			}
		}

	case "pending":
		if err := onPending(ctx, notification); err != nil {
			fmt.Printf("Error processing pending: %v\n", err)
		}

	case "deny", "cancel", "expire", "failure":
		if err := onFailed(ctx, notification); err != nil {
			fmt.Printf("Error processing failed: %v\n", err)
		}
	}

	// Always return OK to Midtrans
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
