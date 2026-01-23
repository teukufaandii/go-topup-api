package response

import (
	"time"
	"topup-api/internal/models"

	"github.com/google/uuid"
)

type GameResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Code         string    `json:"code"`
	Publisher    string    `json:"publisher"`
	Category     string    `json:"category"`
	CategoryCode string    `json:"category_code"`
	Description  string    `json:"description"`
	IconURL      string    `json:"icon_url"`
	BannerURL    string    `json:"banner_url"`
	TotalSold    int       `json:"total_sold"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type GameDetailResponse struct {
	GameResponse
	InputFields []GameInputField  `json:"input_fields"`
	Products    []ProductResponse `json:"products"`
}

type GameInputField struct {
	Name        string             `json:"name"`
	Label       string             `json:"label"`
	Type        string             `json:"type"`
	Placeholder string             `json:"placeholder"`
	Required    bool               `json:"required"`
	Options     []InputFieldOption `json:"options,omitempty"`
}

type InputFieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func ToGameResponse(game *models.Game) *GameResponse {
	return &GameResponse{
		ID:           game.ID,
		Name:         game.Name,
		Code:         game.Code,
		Publisher:    game.Publisher,
		Category:     game.Category.Name,
		CategoryCode: game.Category.Code,
		Description:  game.Description,
		IconURL:      game.IconURL,
		BannerURL:    game.BannerURL,
		Status:       string(game.Status),
		TotalSold:    game.TotalSold,
		CreatedAt:    game.CreatedAt,
	}
}

func ToGameDetailResponse(game *models.Game, products []models.ProductItem) *GameDetailResponse {
	resp := &GameDetailResponse{
		GameResponse: *ToGameResponse(game),
		Products:     make([]ProductResponse, 0, len(products)),
		InputFields:  make([]GameInputField, 0, len(game.InputFields)),
	}

	for _, p := range products {
		resp.Products = append(resp.Products, *ToProductResponse(&p))
	}

	for _, field := range game.InputFields {
		var options []InputFieldOption
		if len(field.Options) > 0 {
			options = make([]InputFieldOption, 0, len(field.Options))
			for _, opt := range field.Options {
				options = append(options, InputFieldOption{
					Value: opt.Value,
					Label: opt.Label,
				})
			}
		}

		resp.InputFields = append(resp.InputFields, GameInputField{
			Name:        field.Name,
			Label:       field.Label,
			Type:        field.Type,
			Placeholder: field.Placeholder,
			Required:    field.Required,
			Options:     options,
		})
	}

	return resp
}

type ProductResponse struct {
	ID              uuid.UUID `json:"id"`
	GameID          uuid.UUID `json:"game_id"`
	SKU             string    `json:"sku"`
	Name            string    `json:"name"`
	Description     string    `json:"description,omitempty"`
	Denomination    int       `json:"denomination"`
	Price           float64   `json:"price"`
	OriginalPrice   float64   `json:"original_price,omitempty"`
	DiscountPercent float64   `json:"discount_percent,omitempty"`
	IconURL         string    `json:"icon_url,omitempty"`
	Status          string    `json:"status"`
}

func ToProductResponse(p *models.ProductItem) *ProductResponse {
	resp := &ProductResponse{
		ID:            p.ID,
		GameID:        p.GameID,
		SKU:           p.SKU,
		Name:          p.Name,
		Description:   p.Description,
		Denomination:  p.Denomination,
		Price:         p.Price,
		OriginalPrice: p.OriginalPrice,
		IconURL:       p.IconURL,
		Status:        string(p.Status),
	}

	if p.HasDiscount() {
		resp.DiscountPercent = p.DiscountPercentage()
	}

	return resp
}
