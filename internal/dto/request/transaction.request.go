package request

import "github.com/google/uuid"

type CreateTransactionRequest struct {
	ProductItemID uuid.UUID `json:"product_item_id" validate:"required"`
	ChannelCode   string    `json:"channel_code" validate:"required"`
	PlayerID      string    `json:"player_id" validate:"required,max=100"`
	ServerID      string    `json:"server_id" validate:"omitempty,max=50"`
	CustomerName  string    `json:"customer_name" validate:"omitempty,max=100"`
	CustomerEmail string    `json:"customer_email" validate:"omitempty,email,max=255"`
	CustomerPhone string    `json:"customer_phone" validate:"omitempty,max=20"`
}

type TransactionFilterRequest struct {
	Status    string `form:"status" validate:"omitempty,oneof=PENDING PAID PROCESSING SUCCESS FAILED REFUNDED EXPIRED"`
	StartDate string `form:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate   string `form:"end_date" validate:"omitempty,datetime=2006-01-02"`
	Page      int    `form:"page" validate:"omitempty,min=1"`
	Limit     int    `form:"limit" validate:"omitempty,min=1,max=100"`
}

type CalculateFee struct {
	Amount float64 `json:"amount" validate:"required"`
	Code   string `json:"code" validate:"required"`
}
