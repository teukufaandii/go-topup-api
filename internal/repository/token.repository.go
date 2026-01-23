package repository

import (
	"context"
	"topup-api/internal/models"

	"gorm.io/gorm"
)

type TokenRepository struct {
	*BaseRepository[models.UserToken]
	db *gorm.DB
}

func NewTokenRepository(db *gorm.DB) *TokenRepository {
	return &TokenRepository{
		BaseRepository: NewBaseRepository[models.UserToken](db),
		db:             db,
	}
}

func (r *TokenRepository) ExistByToken(ctx context.Context, token string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.UserToken{}).Where("refresh_token = ?", token).Count(&count).Error
	return count > 0, err
}

func (r *TokenRepository) DeleteByToken(ctx context.Context, token string) error {
	return r.db.WithContext(ctx).Where("refresh_token = ?", token).Delete(&models.UserToken{}).Error
}
