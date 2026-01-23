package models

type GameCategory struct {
	BaseModel
	Name   string    `gorm:"size:50;uniqueIndex;not null" json:"name"`
	Code   string    `gorm:"size:50;uniqueIndex;not null" json:"code"`
}

func (GameCategory) TableName() string {
	return "game_categories"
}
