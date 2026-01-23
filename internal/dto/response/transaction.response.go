package response

import (
	"time"
	"topup-api/internal/models"

	"github.com/google/uuid"
)

// TransactionResponse represents transaction in API response
type TransactionResponse struct {
	ID            uuid.UUID  `json:"id"`
	InvoiceNumber string     `json:"invoice_number"`
	GameName      string     `json:"game_name"`
	ProductName   string     `json:"product_name"`
	TargetUserID  string     `json:"target_user_id"`
	TargetServer  string     `json:"target_server,omitempty"`
	Amount        float64    `json:"amount"`
	AdminFee      float64    `json:"admin_fee"`
	TotalAmount   float64    `json:"total_amount"`
	Status        string     `json:"status"`
	PaymentMethod string     `json:"payment_method"`
	PaymentToken  string     `json:"payment_token,omitempty"`
	PaymentURL    string     `json:"payment_url,omitempty"`
	PaymentName   string     `json:"payment_name,omitempty"`
	QRCode        string     `json:"qr_code,omitempty"`
	ExpiredAt     time.Time  `json:"expired_at"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// TransactionDetailResponse represents detailed transaction
type TransactionDetailResponse struct {
	TransactionResponse
	Product        ProductResponse        `json:"product"`
	Game           GameResponse           `json:"game"`
	PaymentChannel PaymentChannelResponse `json:"payment_channel"`
	PaymentLogs    []PaymentLogResponse   `json:"payment_logs,omitempty"`
}

// PaymentLogResponse represents payment log entry
type PaymentLogResponse struct {
	EventType string    `json:"event_type"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// TransactionStatsResponse represents user's transaction statistics
type TransactionStatsResponse struct {
	TotalTransactions int     `json:"total_transactions"`
	TotalSpent        float64 `json:"total_spent"`
	SuccessCount      int     `json:"success_count"`
	PendingCount      int     `json:"pending_count"`
	FailedCount       int     `json:"failed_count"`
}

// ToTransactionResponse converts Transaction model to response
func ToTransactionResponse(tx *models.Transaction) *TransactionResponse {
	gameName := tx.Game.Name
	if gameName == "" {
		gameName = tx.ProductItem.Game.Name
	}

	return &TransactionResponse{
		ID:            tx.ID,
		InvoiceNumber: tx.InvoiceNumber,
		GameName:      gameName,
		ProductName:   tx.ProductName,
		TargetUserID:  tx.TargetUserID,
		TargetServer:  tx.TargetServer,
		Amount:        tx.Amount,
		AdminFee:      tx.AdminFee,
		TotalAmount:   tx.TotalAmount,
		Status:        string(tx.Status),
		PaymentMethod: tx.PaymentMethod,
		PaymentToken:  tx.PaymentReference,
		PaymentURL:    tx.PaymentURL,
		PaymentName:   tx.PaymentChannel.Name,
		QRCode:        tx.QRCode,
		ExpiredAt:     tx.ExpiredAt,
		PaidAt:        tx.PaidAt,
		CompletedAt:   tx.CompletedAt,
		CreatedAt:     tx.CreatedAt,
	}
}

func ToTransactionDetailResponse(tx *models.Transaction) *TransactionDetailResponse {
	return &TransactionDetailResponse{
		TransactionResponse: *ToTransactionResponse(tx),
		Product:             *ToProductResponse(&tx.ProductItem),
		Game:                *ToGameResponse(&tx.Game),
		PaymentChannel:      *ToPaymentChannelResponse(&tx.PaymentChannel),
	}
}
