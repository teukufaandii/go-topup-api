package payment

import (
	"context"
	"time"
)

type Gateway interface {
	CreatePayment(ctx context.Context, req CreatePaymentRequest) (*CreatePaymentResponse, error)
	CheckStatus(ctx context.Context, orderID string) (*PaymentStatus, error)
	GetPaymentMethods(ctx context.Context) ([]PaymentMethod, error)
	VerifyNotification(payload map[string]interface{}) bool
}

type CreatePaymentRequest struct {
	OrderID         string          `json:"order_id"`
	GrossAmount     float64         `json:"gross_amount"`
	PaymentType     string          `json:"payment_type"`
	CustomerDetails CustomerDetails `json:"customer_details"`
	ItemDetails     []ItemDetail    `json:"item_details"`
	ExpiryDuration  time.Duration   `json:"expiry_duration"`
	CallbackURL     string          `json:"callback_url"`
}

type CustomerDetails struct {
	Name string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

type ItemDetail struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

type CreatePaymentResponse struct {
	TransactionID   string    `json:"transaction_id"`
	OrderID         string    `json:"order_id"`
	PaymentURL      string    `json:"payment_url"`
	Token           string    `json:"token"`
	RedirectURL     string    `json:"redirect_url"`
	GrossAmount     float64   `json:"gross_amount"`
	PaymentType     string    `json:"payment_type"`
	TransactionTime time.Time `json:"transaction_time"`
	ExpiryTime      time.Time `json:"expiry_time"`

	// For VA/Bank Transfer
	VANumbers []VANumber `json:"va_numbers,omitempty"`

	// For E-Wallet
	Actions []Action `json:"actions,omitempty"`

	// For QRIS
	QRString string `json:"qr_string,omitempty"`
}

type VANumber struct {
	Bank     string `json:"bank"`
	VANumber string `json:"va_number"`
}

type Action struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PaymentStatus struct {
	TransactionID     string     `json:"transaction_id"`
	OrderID           string     `json:"order_id"`
	TransactionStatus string     `json:"transaction_status"`
	FraudStatus       string     `json:"fraud_status"`
	GrossAmount       float64    `json:"gross_amount"`
	PaymentType       string     `json:"payment_type"`
	TransactionTime   time.Time  `json:"transaction_time"`
	SettlementTime    *time.Time `json:"settlement_time,omitempty"`
}

type PaymentMethod struct {
	Type        string   `json:"type"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Channels    []string `json:"channels,omitempty"`
}
