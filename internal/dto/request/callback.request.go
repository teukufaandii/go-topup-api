package request

import "time"

type PaymentCallbackRequest struct {
	MerchantRef   string    `json:"merchant_ref" validate:"required"`
	PaymentRef    string    `json:"payment_ref" validate:"required"`
	InvoiceNumber string    `json:"invoice_number" validate:"required"`
	Status        string    `json:"status" validate:"required"`
	Amount        float64   `json:"amount" validate:"required"`
	PaidAt        time.Time `json:"paid_at"`
	Signature     string    `json:"signature_key"`
}

type PaymentNotificationRequest struct {
	Reference string `json:"reference" validate:"required"`
	Status    string `json:"status" validate:"required"`
	Message   string `json:"message"`
}

type InquiryRequest struct {
	MerchantRef string `json:"merchant_ref" validate:"required"`
}
