package response

import (
	"time"

	"github.com/google/uuid"
)

type AdminGameResponse struct {
	ID          uuid.UUID                `json:"id"`
	Name        string                   `json:"name"`
	Code        string                   `json:"code"`
	Publisher   string                   `json:"publisher"`
	Category    string                   `json:"category"`
	Description string                   `json:"description"`
	IconURL     string                   `json:"icon_url"`
	BannerURL   string                   `json:"banner_url"`
	Status      string                   `json:"status"`
	SortOrder   int                      `json:"sort_order"`
	InputFields []GameInputFieldResponse `json:"input_fields"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

type AdminStatsResponse struct {
	TotalUsers          int     `json:"total_users"`
	TotalTransactions   int     `json:"total_transactions"`
	TotalRevenue        float64 `json:"total_revenue"`
	PendingTransactions int     `json:"pending_transactions"`
}

type GameInputFieldResponse struct {
	Name        string                     `json:"name"`
	Label       string                     `json:"label"`
	Type        string                     `json:"type"`
	Placeholder string                     `json:"placeholder,omitempty"`
	Required    bool                       `json:"required"`
	Options     []InputFieldOptionResponse `json:"options,omitempty"`
}

type InputFieldOptionResponse struct {
	Value string `json:"value"`
	Label string `json:"label"`
}
