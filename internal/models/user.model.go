package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusBanned   UserStatus = "banned"
)

type User struct {
	BaseModel
	Name     string     `gorm:"size:100;not null" json:"name"`
	Email    string     `gorm:"size:255;uniqueIndex;not null" json:"email"`
	Phone    string     `gorm:"size:20" json:"phone"`
	Password string     `gorm:"size:255;not null" json:"-"`
	RoleID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"role_id"`
	Status   UserStatus `gorm:"size:20;default:active" json:"status"`

	// Relations
	Role         Role          `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Transactions []Transaction `gorm:"foreignKey:UserID" json:"transactions,omitempty"`
}

func (User) TableName() string {
	return "users"
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	err := u.BaseModel.BeforeCreate(tx)
	if err != nil {
		return err
	}

	if u.RoleID == uuid.Nil {
		var role Role
		if err := tx.Where("code = ?", "user").First(&role).Error; err != nil {
			return err
		}
		u.RoleID = role.ID
	}

	if u.Status == "" {
		u.Status = UserStatusActive
	}

	return nil
}

func (u *User) IsAdmin() bool {
	return u.Role.Code == "admin"
}
