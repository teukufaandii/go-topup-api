package models

import "gorm.io/gorm"

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusBanned   UserStatus = "banned"
)

type UserRole string

const (
	UserRoleAdmin UserRole = "admin"
	UserRoleUser  UserRole = "user"
)

type User struct {
	BaseModel
	Name     string     `gorm:"size:100;not null" json:"name"`
	Email    string     `gorm:"size:255;uniqueIndex;not null" json:"email"`
	Phone    string     `gorm:"size:20" json:"phone"`
	Password string     `gorm:"size:255;not null" json:"-"`
	Role     UserRole   `gorm:"size:20;default:user" json:"role"`
	Status   UserStatus `gorm:"size:20;default:active" json:"status"`

	// Relations
	Transactions []Transaction `gorm:"foreignKey:UserID" json:"transactions,omitempty"`
}

func (User) TableName() string {
	return "users"
}

func (u *User) BeforeCreate(ctx *gorm.DB) error {
	err := u.BaseModel.BeforeCreate(ctx)
	if err != nil {
		return err
	}
	if u.Role == "" {
		u.Role = UserRoleUser
	}
	if u.Status == "" {
		u.Status = UserStatusActive
	}
	return nil
}

func (u *User) IsAdmin() bool {
	return u.Role == UserRoleAdmin
}
