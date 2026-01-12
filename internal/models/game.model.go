package models

type GameStatus string

const (
	GameStatusActive   GameStatus = "active"
	GameStatusInactive GameStatus = "inactive"
)

type Game struct {
	BaseModel
	Name        string     `gorm:"size:100;not null" json:"name"`
	Code        string     `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Publisher   string     `gorm:"size:100" json:"publisher"`
	Category    string     `gorm:"size:50" json:"category"`
	Description string     `gorm:"type:text" json:"description"`
	IconURL     string     `gorm:"size:255" json:"icon_url"`
	BannerURL   string     `gorm:"size:255" json:"banner_url"`
	Status      GameStatus `gorm:"size:20;default:active" json:"status"`
	SortOrder   int        `gorm:"default:0" json:"sort_order"`
	TotalSold   int        `gorm:"default:0" json:"total_sold"`

	// Input fields config
	InputFields string `gorm:"type:text" json:"input_fields"`

	// Relations
	Products []ProductItem `gorm:"foreignKey:GameID" json:"products,omitempty"`
}

func (Game) TableName() string {
	return "games"
}

type GameInputField struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Type        string `json:"type"`
	Placeholder string `json:"placeholder"`
	Required    bool   `json:"required"`
	Options     []struct {
		Value string `json:"value"`
		Label string `json:"label"`
	} `json:"options,omitempty"`
}
