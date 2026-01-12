package models

type ChannelStatus string

const (
	ChannelStatusActive   ChannelStatus = "active"
	ChannelStatusInactive ChannelStatus = "inactive"
)

type ChannelType string

const (
	ChannelTypeVA      ChannelType = "virtual_account"
	ChannelTypeEwallet ChannelType = "ewallet"
	ChannelTypeQRIS    ChannelType = "qris"
	ChannelTypeCC      ChannelType = "credit_card"
	ChannelTypeStore   ChannelType = "convenience_store"
)

type PaymentChannel struct {
	BaseModel
	Code        string      `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name        string      `gorm:"size:100;not null" json:"name"`
	Type        ChannelType `gorm:"size:30" json:"type"`
	Provider    string      `gorm:"size:50" json:"provider"`
	Description string      `gorm:"type:text" json:"description"`
	IconURL     string      `gorm:"size:255" json:"icon_url"`

	FeeFlat    float64 `gorm:"type:decimal(12,2);default:0" json:"fee_flat"`
	FeePercent float64 `gorm:"type:decimal(5,2);default:0" json:"fee_percent"`

	MinAmount float64 `gorm:"type:decimal(12,2);default:0" json:"min_amount"`
	MaxAmount float64 `gorm:"type:decimal(12,2);default:0" json:"max_amount"`

	Status    ChannelStatus `gorm:"size:20;default:active" json:"status"`
	SortOrder int           `gorm:"default:0" json:"sort_order"`

	Config string `gorm:"type:text" json:"config"`
}

func (PaymentChannel) TableName() string {
	return "payment_channels"
}

func (pc *PaymentChannel) CalculateFee(amount float64) float64 {
	return pc.FeeFlat + (amount * pc.FeePercent / 100)
}

func (pc *PaymentChannel) IsWithinLimit(amount float64) bool {
	if pc.MinAmount > 0 && amount < pc.MinAmount {
		return false
	}

	if pc.MaxAmount > 0 && amount > pc.MaxAmount {
		return false
	}

	return true
}
