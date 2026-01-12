package response

import (
	"topup-api/internal/models"

	"github.com/google/uuid"
)

// PaymentChannelResponse represents payment channel in API
type PaymentChannelResponse struct {
    ID         uuid.UUID    `json:"id"`
    Code       string  `json:"code"`
    Name       string  `json:"name"`
    Type       string  `json:"type"`
    Provider   string  `json:"provider"`
    IconURL    string  `json:"icon_url,omitempty"`
    FeeFlat    float64 `json:"fee_flat"`
    FeePercent float64 `json:"fee_percent"`
    MinAmount  float64 `json:"min_amount"`
    MaxAmount  float64 `json:"max_amount"`
}

// ToPaymentChannelResponse converts model to response
func ToPaymentChannelResponse(ch *models.PaymentChannel) *PaymentChannelResponse {
    return &PaymentChannelResponse{
        ID:         ch.ID,
        Code:       ch.Code,
        Name:       ch.Name,
        Type:       string(ch.Type),
        Provider:   ch.Provider,
        FeeFlat:    ch.FeeFlat,
        FeePercent: ch.FeePercent,
        MinAmount:  ch.MinAmount,
        MaxAmount:  ch.MaxAmount,
    }
}

// PaymentChannelGroupResponse groups channels by provider/type
type PaymentChannelGroupResponse struct {
    Provider string                   `json:"provider"`
    Type     string                   `json:"type"`
    Channels []PaymentChannelResponse `json:"channels"`
}

// FeeCalculationResponse represents fee calculation result
type FeeCalculationResponse struct {
    Amount      float64 `json:"amount"`
    FeePercent  float64 `json:"fee_percent"`
    FeeFlat     float64 `json:"fee_flat"`
    FeeAmount   float64 `json:"fee_amount"`
    TotalAmount float64 `json:"total_amount"`
}