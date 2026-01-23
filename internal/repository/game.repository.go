package repository

import (
	"context"
	"errors"
	"topup-api/internal/models"

	"github.com/google/uuid"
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

func (r *GameRepository) FindAllActive(ctx context.Context, page, limit int) ([]models.Game, int64, error) {
	var games []models.Game
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Game{}).Where("status = ?", "active")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit

	err := query.
		Preload("Category").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&games).Error

	return games, total, err
}

func (r *GameRepository) FindByCode(ctx context.Context, code string) (*models.Game, error) {
	var game models.Game
	err := r.db.WithContext(ctx).
		Preload("Category").
		Where("code = ? AND status = 'active'", code).
		First(&game).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &game, err
}

func (r *GameRepository) FindById(ctx context.Context, id uuid.UUID) (*models.Game, error) {
	var game models.Game
	err := r.db.WithContext(ctx).
		Preload("Category").
		First(&game, "id = ?", id).
		Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &game, err
}

func (r *GameRepository) Search(ctx context.Context, query string) ([]models.Game, error) {
	var games []models.Game
	searchQuery := "%" + query + "%"
	err := r.db.WithContext(ctx).
		Preload("Category").
		Where("status = 'active' AND (name ILIKE ? OR publisher ILIKE ?)", searchQuery, searchQuery).
		Order("name ASC").
		Find(&games).Error
	return games, err
}

func (r *GameRepository) FindByCategory(ctx context.Context, categoryCode string, page, limit int) ([]models.Game, error) {
	var games []models.Game
	err := r.db.WithContext(ctx).
		Preload("Category").
		Joins("JOIN game_categories ON game_categories.id = games.category_id").
		Where("games.status = 'active' AND game_categories.code = ?", categoryCode).
		Order("games.name ASC").
		Find(&games).Error
	return games, err
}

func (r *GameRepository) FindByPopular(ctx context.Context, limit int) ([]models.Game, error) {
	var games []models.Game
	err := r.db.WithContext(ctx).
		Preload("Category").
		Where("status = 'active'").
		Order("total_sold DESC").
		Limit(limit).
		Find(&games).Error
	return games, err
}

func (r *GameRepository) FindCategoryByCode(ctx context.Context, code string) (*models.GameCategory, error) {
	var category models.GameCategory
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&category).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &category, err
}

func (r *GameRepository) IncrementTotalSold(ctx context.Context, gameID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.Game{}).
		Where("id = ?", gameID).
		Update("total_sold", gorm.Expr("total_sold + 1")).Error
}

func (r *GameRepository) Create(ctx context.Context, game *models.Game) error {
	return r.db.WithContext(ctx).Create(game).Error
}

func (r *GameRepository) Update(ctx context.Context, game *models.Game) error {
	return r.db.WithContext(ctx).Save(game).Error
}

func (r *GameRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Game{}, id).Error
}
