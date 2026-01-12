package repository

import (
	"context"
	"errors"
	"topup-api/internal/models"

	"gorm.io/gorm"
)

type PaymentChannelRepository struct {
	*BaseRepository[models.PaymentChannel]
	db *gorm.DB
}

func NewPaymentChannelRepository(db *gorm.DB) *PaymentChannelRepository {
	return &PaymentChannelRepository{
		BaseRepository: NewBaseRepository[models.PaymentChannel](db),
		db:             db,
	}
}

func (r *PaymentChannelRepository) FindByCode(ctx context.Context, code string) (*models.PaymentChannel, error) {
	var channel models.PaymentChannel
	err := r.db.WithContext(ctx).
		Where("code = ? AND status = 'active'", code).
		First(&channel).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &channel, err
}

func (r *PaymentChannelRepository) FindAllActive(ctx context.Context) ([]models.PaymentChannel, error) {
	var channels []models.PaymentChannel
	err := r.db.WithContext(ctx).
		Where("status = 'active'").
		Order("name ASC").
		Find(&channels).Error
	return channels, err
}

func (r *PaymentChannelRepository) FindByType(ctx context.Context, paymentType string) ([]models.PaymentChannel, error) {
	var channels []models.PaymentChannel
	err := r.db.WithContext(ctx).
		Where("type = ? AND status = 'active'", paymentType).
		Find(&channels).Error
	return channels, err
}

func (r *PaymentChannelRepository) FindByProvider(ctx context.Context, provider string) ([]models.PaymentChannel, error) {
	var channels []models.PaymentChannel
	err := r.db.WithContext(ctx).
		Where("provider = ? AND status = 'active'", provider).
		Find(&channels).Error
	return channels, err
}
