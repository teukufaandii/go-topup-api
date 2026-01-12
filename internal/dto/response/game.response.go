package response

import (
	"time"
	"topup-api/internal/models"

	"github.com/google/uuid"
)

// GameResponse represents game data in API response
type GameResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Publisher   string    `json:"publisher"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	IconURL     string    `json:"icon_url"`
	BannerURL   string    `json:"banner_url"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// GameDetailResponse represents detailed game with products
type GameDetailResponse struct {
	GameResponse
	InputFields []GameInputField  `json:"input_fields"`
	Products    []ProductResponse `json:"products"`
}

// GameInputField represents required input for top-up
type GameInputField struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Type        string `json:"type"`
	Placeholder string `json:"placeholder"`
	Required    bool   `json:"required"`
}

// ToGameResponse converts Game model to GameResponse
func ToGameResponse(game *models.Game) *GameResponse {
	return &GameResponse{
		ID:          game.ID,
		Name:        game.Name,
		Code:        game.Code,
		Publisher:   game.Publisher,
		Category:    game.Category,
		Description: game.Description,
		IconURL:     game.IconURL,
		BannerURL:   game.BannerURL,
		Status:      string(game.Status),
		CreatedAt:   game.CreatedAt,
	}
}

// ToGameDetailResponse converts Game with products
func ToGameDetailResponse(game *models.Game, products []models.ProductItem) *GameDetailResponse {
	resp := &GameDetailResponse{
		GameResponse: *ToGameResponse(game),
		Products:     make([]ProductResponse, 0, len(products)),
	}

	for _, p := range products {
		resp.Products = append(resp.Products, *ToProductResponse(&p))
	}

	return resp
}

// ProductResponse represents product item in API response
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
	Status          string    `json:"status"`
}

// ToProductResponse converts ProductItem model to response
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
		Status:        string(p.Status),
	}

	if p.HasDiscount() {
		resp.DiscountPercent = p.DiscountPercentage()
	}

	return resp
}
