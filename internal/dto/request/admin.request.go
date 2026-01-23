package request

import "github.com/google/uuid"

type AddGameRequest struct {
	Name        string `json:"name" binding:"required"`
	Code        string `json:"code" binding:"required"`
	Publisher   string `json:"publisher" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Description string `json:"description"`
	IconURL     string `json:"icon_url" binding:"required,url"`
	BannerURL   string `json:"banner_url" binding:"required,url"`
	Status      string `json:"status" binding:"omitempty,oneof=active inactive"`
	SortOrder   int    `json:"sort_order" binding:"omitempty,min=0"`

	InputFields []GameInputFieldRequest `json:"input_fields" binding:"required,dive"`
}

type GameInputFieldRequest struct {
	Name        string                    `json:"name" binding:"required"`
	Label       string                    `json:"label" binding:"required"`
	Type        string                    `json:"type" binding:"required,oneof=text number select"`
	Placeholder string                    `json:"placeholder"`
	Required    bool                      `json:"required"`
	Options     []InputFieldOptionRequest `json:"options" binding:"dive"`
}

type InputFieldOptionRequest struct {
	Value string `json:"value" binding:"required"`
	Label string `json:"label" binding:"required"`
}

type AddGameCategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

type AddRoleRequest struct {
	Name string `json:"name" binding:"required"`
}

type UpdateTransactionRequest struct {
	Status string `json:"status" binding:"required"`
}

type AddProductRequest struct {
    GameID        uuid.UUID `json:"game_id" form:"game_id"`
    SKU           string    `json:"sku" form:"sku"`
    Name          string    `json:"name" form:"name"`
    Description   string    `json:"description" form:"description"`
    Denomination  int       `json:"denomination" form:"denomination"`
    Price         float64   `json:"price" form:"price"`
    OriginalPrice float64   `json:"original_price" form:"original_price"`
    Status        string    `json:"status" form:"status"`
    SortOrder     int       `json:"sort_order" form:"sort_order"`
    ProviderCode  string    `json:"provider_code" form:"provider_code"`
    ProviderSKU   string    `json:"provider_sku" form:"provider_sku"`
    IconURL       string    `json:"icon_url"`
}
