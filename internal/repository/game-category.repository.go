package repository

import (
	"context"
	"errors"
	"topup-api/internal/models"

	"gorm.io/gorm"
)

type GameCategoryRepository struct {
	*BaseRepository[models.GameCategory]
	db *gorm.DB
}

func NewGameCategoryRepository(db *gorm.DB) *GameCategoryRepository {
	return &GameCategoryRepository{
		BaseRepository: NewBaseRepository[models.GameCategory](db),
		db:             db,
	}
}

func (r *GameCategoryRepository) FindAllCategories(ctx context.Context) ([]models.GameCategory, error) {
	var categories []models.GameCategory
	err := r.db.WithContext(ctx).Find(&categories).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return categories, err
}
