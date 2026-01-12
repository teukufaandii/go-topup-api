package repository

import (
	"context"
	"errors"
	"topup-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductRepository struct {
	*BaseRepository[models.ProductItem]
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		BaseRepository: NewBaseRepository[models.ProductItem](db),
		db:             db,
	}
}

func (r *ProductRepository) FindByGameID(ctx context.Context, gameID uuid.UUID) ([]models.ProductItem, error) {
    var products []models.ProductItem
    err := r.db.WithContext(ctx).
        Where("game_id = ? AND status = 'active'", gameID).
        Order("price ASC").
        Find(&products).Error
    return products, err
}

func (r *ProductRepository) FindBySKU(ctx context.Context, sku string) (*models.ProductItem, error) {
	var product models.ProductItem
	err := r.db.WithContext(ctx).
		Preload("Game").
		Where("sku = ? AND status = 'active'", sku).
		First(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &product, err
}

func (r *ProductRepository) FindActiveByID(ctx context.Context, id uuid.UUID) (*models.ProductItem, error) {
	var product models.ProductItem
	err := r.db.WithContext(ctx).
		Preload("Game").
		Where("id = ? AND status = 'active'", id).
		First(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &product, err
}
