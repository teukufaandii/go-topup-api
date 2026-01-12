package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uuid.UUID      `gorm:"primaryKey;type:uuid;" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeleteAt  gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

func (b *BaseModel) BeforeCreate(tx *gorm.DB) error {
    fmt.Println(">>> DEBUG: Hook BeforeCreate terpanggil!") // Cek terminal
    if b.ID == uuid.Nil {
        b.ID = uuid.New()
        fmt.Println(">>> DEBUG: UUID Baru dibuat:", b.ID)
    }
    return nil
}

type Table interface {
	TableName() string
}
