package models

import (
	"time"

	"github.com/google/uuid"
)

type UserToken struct {
	BaseModel
	UserID       uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	RefreshToken string    `gorm:"size:255;not null" json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (UserToken) TableName() string {
	return "user_tokens"
}
