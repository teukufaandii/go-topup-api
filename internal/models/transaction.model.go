package models

import (
	"time"

	"github.com/google/uuid"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusPaid      TransactionStatus = "paid"
	TransactionStatusProcess   TransactionStatus = "processing"
	TransactionStatusSuccess   TransactionStatus = "success"
	TransactionStatusFailed    TransactionStatus = "failed"
	TransactionStatusCancelled TransactionStatus = "cancelled"
	TransactionStatusRefunded  TransactionStatus = "refunded"
)

type Transaction struct {
	BaseModel
	UserID        uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	ProductItemID uuid.UUID      `gorm:"not null" json:"product_item_id"`
	GameID        uuid.UUID      `gorm:"not null;index" json:"game_id"`
	ChannelID     uuid.UUID      `gorm:"not null" json:"channel_id"`

	InvoiceNumber string `gorm:"size:50;uniqueIndex;not null" json:"invoice_number"`

	TargetUserID   string `gorm:"size:100;not null" json:"target_user_id"`
	TargetServer   string `gorm:"size:100" json:"target_server"`
	TargetUsername string `gorm:"size:100" json:"target_username"`

	ProductName string `gorm:"size:100;not null" json:"product_name"`
	ProductSKU  string `gorm:"size:50;not null" json:"product_sku"`

	Amount         float64 `gorm:"type:decimal(12,2);not null" json:"amount"`
	AdminFee       float64 `gorm:"type:decimal(12,2);default:0" json:"admin_fee"`
	DiscountAmount float64 `gorm:"type:decimal(12,2);default:0" json:"discount_amount"`
	TotalAmount    float64 `gorm:"type:decimal(12,2);not null" json:"total_amount"`

	PaymentMethod    string `gorm:"size:50" json:"payment_method"`
	PaymentReference string `gorm:"size:100" json:"payment_reference"`
	PaymentURL       string `gorm:"size:500" json:"payment_url"`
	QRCode           string `gorm:"type:text" json:"qr_code"`

	Status     TransactionStatus `gorm:"size:20;default:pending" json:"status"`
	FailReason string            `gorm:"type:text" json:"fail_reason"`

	ProviderRef    string `gorm:"size:100" json:"provider_ref"`
	ProviderStatus string `gorm:"size:50" json:"provider_status"`

	ExpiredAt   time.Time  `json:"expired_at"`
	PaidAt      *time.Time `json:"paid_at"`
	CompletedAt *time.Time `json:"completed_at"`

	User           User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	ProductItem    ProductItem    `gorm:"foreignKey:ProductItemID" json:"product_item,omitempty"`
	Game           Game           `gorm:"foreignKey:GameID" json:"game,omitempty"`
	PaymentChannel PaymentChannel `gorm:"foreignKey:ChannelID" json:"payment_channel,omitempty"`
	PaymentLogs    []PaymentLog   `gorm:"foreignKey:TransactionID" json:"payment_logs,omitempty"`
}

func (Transaction) TableName() string {
	return "transactions"
}

func (t *Transaction) IsPending() bool {
	return t.Status == TransactionStatusPending
}

func (t *Transaction) IsFinal() bool {
	return t.Status == TransactionStatusSuccess ||
		t.Status == TransactionStatusFailed ||
		t.Status == TransactionStatusCancelled ||
		t.Status == TransactionStatusRefunded
}

func (t *Transaction) CanBeCancelled() bool {
	return t.Status == TransactionStatusPending
}
