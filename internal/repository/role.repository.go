package repository

import (
    "topup-api/internal/models"

    "gorm.io/gorm"
)

type RoleRepository struct {
    *BaseRepository[models.Role]
    db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
    return &RoleRepository{
        BaseRepository: NewBaseRepository[models.Role](db),
        db:             db,
    }
}