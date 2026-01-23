package repository

import (
	"context"
	"errors"
	"time"
	"topup-api/internal/dto/request"
	"topup-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TransactionRepository struct {
	*BaseRepository[models.Transaction]
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{
		BaseRepository: NewBaseRepository[models.Transaction](db),
		db:             db,
	}
}

func (r *TransactionRepository) FindByInvoice(ctx context.Context, invoice string) (*models.Transaction, error) {
	var tx models.Transaction
	err := r.db.WithContext(ctx).
		Preload("ProductItem").
		Preload("ProductItem.Game").
		Preload("PaymentChannel").
		Where("invoice_number = ?", invoice).
		First(&tx).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &tx, err
}

func (r *TransactionRepository) FindByUserId(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.WithContext(ctx).
		Preload("ProductItem").
		Preload("ProductItem.Game").
		Preload("PaymentChannel").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&transactions).Error
	return transactions, err
}

func (r *TransactionRepository) FindByUserIDAndStatus(
	ctx context.Context,
	userID uuid.UUID,
	status models.TransactionStatus,
) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, status).
		Find(&transactions).Error
	return transactions, err
}

func (r *TransactionRepository) FindByIdAndTxId(
	ctx context.Context,
	userID uuid.UUID,
	transactionID uuid.UUID,
) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, transactionID).
		First(&transaction).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &transaction, err
}

func (r *TransactionRepository) FindByUserIDWithFilter(ctx context.Context, userID uuid.UUID, filter *request.TransactionFilterRequest) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Transaction{}).Where("user_id = ?", userID)

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if filter.StartDate != "" && filter.EndDate != "" {
		query = query.Where("created_at BETWEEN ? AND ?", filter.StartDate, filter.EndDate)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.Limit

	err := query.
		Preload("ProductItem").
		Preload("ProductItem.Game").
		Preload("PaymentChannel").
		Order("created_at DESC").
		Limit(filter.Limit).
		Offset(offset).
		Find(&transactions).Error

	return transactions, total, err
}

func (r *TransactionRepository) UpdateStatus(
	ctx context.Context,
	id uuid.UUID,
	status models.TransactionStatus,
) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	if status == models.TransactionStatusSuccess {
		now := time.Now()
		updates["completed_at"] = &now
	}

	return r.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (r *TransactionRepository) FindPendingExpired(ctx context.Context, expiredBefore time.Time) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.WithContext(ctx).
		Where("status = ? AND created_at < ?", models.TransactionStatusPending, expiredBefore).
		Find(&transactions).Error
	return transactions, err
}

func (r *TransactionRepository) GetStatsByUser(ctx context.Context, userID uuid.UUID) (*TransactionStats, error) {
	var stats TransactionStats

	err := r.db.WithContext(ctx).
		Model(&models.Transaction{}).
		Select("COUNT(*) as total_transactions, COALESCE(SUM(total_amount), 0) as total_spent").
		Where("user_id = ? AND status = ?", userID, models.TransactionStatusSuccess).
		Scan(&stats).Error

	return &stats, err
}

func (r *TransactionRepository) GetDashboardStats(ctx context.Context) (*TransactionDashboardStats, error) {
	var stats TransactionDashboardStats

	err := r.db.WithContext(ctx).Model(&models.Transaction{}).
		Select(`
            COUNT(*) as total_transactions,
            COALESCE(SUM(CASE WHEN status = 'success' THEN total_amount ELSE 0 END), 0) as total_revenue,
            COUNT(CASE WHEN status = 'pending' THEN 1 END) as pending_transactions
        `).
		Scan(&stats).Error

	if err != nil {
		return nil, err
	}

	return &stats, nil
}

func (r *TransactionRepository) GetAllTransactions(ctx context.Context) ([]models.Transaction, error) {
	var transactions []models.Transaction

	err := r.db.WithContext(ctx).
		Preload("ProductItem").
		Preload("ProductItem.Game").
		Preload("PaymentChannel").
		Preload("User").
		Order("created_at DESC").
		Find(&transactions).Error

	return transactions, err
}

type TransactionDashboardStats struct {
	TotalTransactions   int64   `gorm:"column:total_transactions"`
	TotalRevenue        float64 `gorm:"column:total_revenue"`
	PendingTransactions int64   `gorm:"column:pending_transactions"`
}

type TransactionStats struct {
	TotalTransactions int64   `json:"total_transactions"`
	TotalSpent        float64 `json:"total_spent"`
	SuccessCount      int64   `json:"success_count"`
	PendingCount      int64   `json:"pending_count"`
	FailedCount       int64   `json:"failed_count"`
}
