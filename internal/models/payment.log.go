package models

import "github.com/google/uuid"

type PaymentLog struct {
	BaseModel
	TransactionID uuid.UUID `gorm:"type:uuid;not null;index" json:"transaction_id"`
	EventType     string    `gorm:"size:50;not null" json:"event_type"`
	Status        string    `gorm:"size:50" json:"status"`
	Message       string    `gorm:"type:text" json:"message"`
	RawData       string    `gorm:"type:text" json:"raw_data"`
	IPAddress     string    `gorm:"size:45" json:"ip_address"`
	UserAgent     string    `gorm:"size:255" json:"user_agent"`

	Transaction Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
}

func (PaymentLog) TableName() string {
	return "payment_logs"
}

const (
	EventPaymentCreated   = "PAYMENT_CREATED"
	EventPaymentPending   = "PAYMENT_PENDING"
	EventPaymentSuccess   = "PAYMENT_SUCCESS"
	EventPaymentFailed    = "PAYMENT_FAILED"
	EventPaymentExpired   = "PAYMENT_EXPIRED"
	EventCallbackReceived = "CALLBACK_RECEIVED"
	EventTopUpProcess     = "TOPUP_PROCESSING"
	EventTopUpSuccess     = "TOPUP_SUCCESS"
	EventTopUpFailed      = "TOPUP_FAILED"
	EventRefundInitiated  = "REFUND_INITIATED"
	EventRefundSuccess    = "REFUND_SUCCESS"
)
