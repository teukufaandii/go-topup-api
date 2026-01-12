package models

import "github.com/google/uuid"

type ProductStatus string

const (
	ProductStatusActive   ProductStatus = "active"
	ProductStatusInactive ProductStatus = "inactive"
)

type ProductItem struct {
	BaseModel
	GameID        uuid.UUID     `gorm:"type:uuid;not null;index" json:"game_id"`
	SKU           string        `gorm:"size:50;uniqueIndex;not null" json:"sku"`
	Name          string        `gorm:"size:100;not null" json:"name"`
	Description   string        `gorm:"type:text" json:"description"`
	Denomination  int           `gorm:"not null" json:"denomination"`
	Price         float64       `gorm:"type:decimal(12,2);not null" json:"price"`
	OriginalPrice float64       `gorm:"type:decimal(12,2)" json:"original_price"`
	IconURL       string        `gorm:"size:255" json:"icon_url"`
	Status        ProductStatus `gorm:"size:20;default:active" json:"status"`
	SortOrder     int           `gorm:"default:0" json:"sort_order"`

	ProviderCode string `gorm:"size:50" json:"provider_code"`
	ProviderSKU  string `gorm:"size:100" json:"provider_sku"`

	// Relations
	Game Game `gorm:"foreignKey:GameID" json:"game,omitempty"`
}

func (ProductItem) TableName() string {
	return "product_items"
}

func (p *ProductItem) HasDiscount() bool {
	return p.OriginalPrice > 0 && p.OriginalPrice > p.Price
}

func (p *ProductItem) DiscountPercentage() float64 {
	if !p.HasDiscount() {
		return 0
	}

	return (p.OriginalPrice - p.Price) / p.OriginalPrice * 100
}
