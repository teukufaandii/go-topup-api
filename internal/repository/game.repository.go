package repository

import (
	"context"
	"errors"
	"topup-api/internal/models"

	"gorm.io/gorm"
)

type GameRepository struct {
	*BaseRepository[models.Game]
	db *gorm.DB
}

func NewGameRepository(db *gorm.DB) *GameRepository {
	return &GameRepository{
		BaseRepository: NewBaseRepository[models.Game](db),
		db:             db,
	}
}

func (r *GameRepository) FindByCode(ctx context.Context, code string) (*models.Game, error) {
	var game models.Game
	err := r.db.WithContext(ctx).Where("code = ? AND status = 'active'", code).First(&game).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &game, err
}

func (r *GameRepository) FindAllActive(ctx context.Context) ([]models.Game, error) {
	var games []models.Game
	err := r.db.WithContext(ctx).Where("status = 'active'").Order("name ASC").First(&games).Error
	return games, err
}

func (r *GameRepository) FindWithProducts(ctx context.Context, code string) (*models.Game, error) {
    var game models.Game
    err := r.db.WithContext(ctx).
        Preload("ProductItems", "status = 'active'").
        Where("code = ? AND status = 'active'", code).
        First(&game).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, ErrNotFound
    }
    return &game, err
}

func (r *GameRepository) Search(ctx context.Context, query string) ([]models.Game, error) {
    var games []models.Game
    searchQuery := "%" + query + "%"
    err := r.db.WithContext(ctx).
        Where("status = 'active' AND (name ILIKE ? OR publisher ILIKE ?)", searchQuery, searchQuery).
        Order("name ASC").
        Find(&games).Error
    return games, err
}

func (r *GameRepository) FindByPopular(ctx context.Context, limit int) ([]models.Game, error) {
	var games []models.Game
	err := r.db.WithContext(ctx).
		Where("status = 'active'").
		Order("total_sold DESC").
		Limit(limit).
		Find(&games).Error
	return games, err
}

func (r *GameRepository) FindByCategory(ctx context.Context, category string, page, limit int) ([]models.Game, error) {
	var games []models.Game
	err := r.db.WithContext(ctx).
		Where("status = 'active' AND category = ?", category).
		Order("name ASC").
		Find(&games).Error
	return games, err
}