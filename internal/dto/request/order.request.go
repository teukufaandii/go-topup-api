package request

import "github.com/google/uuid"

type CreateOrderRequest struct {
	ProductID     uuid.UUID `json:"product_id" validate:"required"`
	ChannelCode   string    `json:"channel_code" validate:"required,max=50"`
	TargetUserID  string    `json:"target_user_id" validate:"required,max=100"`
	TargetServer  string    `json:"target_server" validate:"omitempty,max=50"`
	CustomerName  string    `json:"customer_name" validate:"omitempty,max=100"`
	CustomerEmail string    `json:"customer_email" validate:"omitempty,email,max=255"`
	CustomerPhone string    `json:"customer_phone" validate:"omitempty,max=20"`
}

type CancelTransactionRequest struct {
	Reason string `json:"reason" validate:"omitempty,max=500"`
}
