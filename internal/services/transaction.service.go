package services

import (
	"context"
	"errors"
	"fmt"
	"time"
	"topup-api/internal/dto/request"
	"topup-api/internal/dto/response"
	"topup-api/internal/models"
	"topup-api/internal/repository"
	"topup-api/pkg/payment"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrProductNotFound     = errors.New("product not found")
	ErrProductNotAvailable = errors.New("product is not available")
	ErrChannelNotFound     = errors.New("payment channel not found")
	ErrChannelNotAvailable = errors.New("payment channel is not available")
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrUnauthorized        = errors.New("unauthorized access")
	ErrCannotCancel        = errors.New("transaction cannot be cancelled")
)

type TransactionService interface {
	CreateOrder(ctx context.Context, userID uuid.UUID, req *request.CreateTransactionRequest) (*response.TransactionResponse, error)
	GetTransactionByInvoice(ctx context.Context, invoice string) (*response.TransactionResponse, error)
	GetUserTransactions(ctx context.Context, userID uuid.UUID, filter *request.TransactionFilterRequest) (*response.PaginatedResponse, error)
	CancelTransaction(ctx context.Context, userID, transactionID uuid.UUID) error
	GetTransactionStats(ctx context.Context, userID uuid.UUID) (*response.TransactionStatsResponse, error)
	HandlePaymentCallback(ctx context.Context, req *request.PaymentCallbackRequest) error
	CheckPaymentStatus(ctx context.Context, transactionID uuid.UUID) (*response.TransactionResponse, error)
	GetPaymentGateway() payment.Gateway
}

type transactionService struct {
	db              *gorm.DB
	transactionRepo repository.TransactionRepository
	productRepo     repository.ProductRepository
	channelRepo     repository.PaymentChannelRepository
	gameRepo        repository.GameRepository
	paymentGateway  payment.Gateway
}

func NewTransactionService(
	db *gorm.DB,
	transactionRepo repository.TransactionRepository,
	productRepo repository.ProductRepository,
	channelRepo repository.PaymentChannelRepository,
	gameRepo repository.GameRepository,
	paymentGateway payment.Gateway,
) TransactionService {
	return &transactionService{
		db:              db,
		transactionRepo: transactionRepo,
		productRepo:     productRepo,
		channelRepo:     channelRepo,
		gameRepo:        gameRepo,
		paymentGateway:  paymentGateway,
	}
}

func (s *transactionService) CreateOrder(ctx context.Context, userID uuid.UUID, req *request.CreateTransactionRequest) (*response.TransactionResponse, error) {
	product, err := s.productRepo.FindActiveByID(ctx, req.ProductItemID)
	if err != nil {
		return nil, ErrProductNotFound
	}

	if product.Status != models.ProductStatusActive {
		return nil, ErrProductNotAvailable
	}

	channel, err := s.channelRepo.FindByCode(ctx, req.ChannelCode)
	if err != nil {
		return nil, ErrChannelNotFound
	}

	if channel.Status != models.ChannelStatusActive {
		return nil, ErrChannelNotAvailable
	}

	adminFee := channel.CalculateFee(product.Price)
	totalAmount := product.Price + adminFee

	if !channel.IsWithinLimit(totalAmount) {
		return nil, errors.New("amount is outside payment channel limits")
	}

	invoiceNumber := generateInvoiceNumber()

	var transaction *models.Transaction
	err = s.db.Transaction(func(tx *gorm.DB) error {
		transaction = &models.Transaction{
			UserID:        userID,
			ProductItemID: product.ID,
			GameID:        product.GameID,
			ChannelID:     channel.ID,
			InvoiceNumber: invoiceNumber,
			TargetUserID:  req.PlayerID,
			TargetServer:  req.ServerID,
			ProductName:   product.Name,
			ProductSKU:    product.SKU,
			Amount:        product.Price,
			AdminFee:      adminFee,
			TotalAmount:   totalAmount,
			Status:        models.TransactionStatusPending,
			PaymentMethod: channel.Code,
			ExpiredAt:     time.Now().Add(24 * time.Hour),
		}
		return tx.Create(transaction).Error
	})

	if err != nil {
		return nil, errors.New("failed to create transaction")
	}

	paymentItems := []payment.ItemDetail{
		{
			ID:       product.BaseModel.ID.String(),
			Name:     product.Name,
			Price:    product.Price,
			Quantity: 1,
		},
	}

	if adminFee > 0 {
		paymentItems = append(paymentItems, payment.ItemDetail{
			ID:       "ADMIN-FEE",
			Name:     "Biaya Admin",
			Price:    adminFee,
			Quantity: 1,
		})
	}

	paymentReq := payment.CreatePaymentRequest{
		OrderID:     invoiceNumber,
		GrossAmount: totalAmount,
		PaymentType: channel.Code,
		CustomerDetails: payment.CustomerDetails{
			Name:  req.CustomerName,
			Email: req.CustomerEmail,
			Phone: req.CustomerPhone,
		},
		ItemDetails:    paymentItems,
		ExpiryDuration: 24 * time.Hour,
		CallbackURL:    "https://api.domain-anda.com/v1/callbacks/midtrans",
	}

	paymentResp, err := s.paymentGateway.CreatePayment(ctx, paymentReq)
	if err != nil {
		_ = s.transactionRepo.UpdateStatus(ctx, transaction.ID, models.TransactionStatusFailed)
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	transaction.PaymentReference = paymentResp.Token
	transaction.PaymentURL = paymentResp.PaymentURL
	transaction.QRCode = paymentResp.QRString

	if err := s.transactionRepo.Update(ctx, transaction); err != nil {
		return nil, errors.New("failed to update transaction reference")
	}

	game, err := s.gameRepo.FindById(ctx, product.GameID)
	if err == nil {
		transaction.Game = *game
	}

	return response.ToTransactionResponse(transaction), nil
}

func (s *transactionService) GetTransactionByInvoice(ctx context.Context, invoice string) (*response.TransactionResponse, error) {
	transaction, err := s.transactionRepo.FindByInvoice(ctx, invoice)
	if err != nil {
		return nil, err
	}

	return response.ToTransactionResponse(transaction), nil
}

func (s *transactionService) GetUserTransactions(ctx context.Context, userID uuid.UUID, filter *request.TransactionFilterRequest) (*response.PaginatedResponse, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}

	limit := filter.Limit
	if limit < 1 || limit > 100 {
		limit = 10
	}

	transactions, total, err := s.transactionRepo.FindByUserIDWithFilter(ctx, userID, filter)
	if err != nil {
		return nil, errors.New("failed to fetch transactions")
	}

	var responses []response.TransactionResponse
	for _, tx := range transactions {
		responses = append(responses, *response.ToTransactionResponse(&tx))
	}

	return response.NewPaginatedResponse(responses, page, limit, total), nil
}

func (s *transactionService) CancelTransaction(ctx context.Context, userID, transactionID uuid.UUID) error {
	transaction, err := s.transactionRepo.FindById(ctx, transactionID)
	if err != nil {
		return ErrTransactionNotFound
	}

	if transaction.UserID != userID {
		return ErrUnauthorized
	}

	if !transaction.CanBeCancelled() {
		return ErrCannotCancel
	}

	transaction.Status = models.TransactionStatusCancelled
	return s.transactionRepo.Update(ctx, transaction)
}

func (s *transactionService) GetTransactionStats(ctx context.Context, userID uuid.UUID) (*response.TransactionStatsResponse, error) {
	stats, err := s.transactionRepo.GetStatsByUser(ctx, userID)
	if err != nil {
		return nil, errors.New("failed to fetch stats")
	}

	return &response.TransactionStatsResponse{
		TotalTransactions: int(stats.TotalTransactions),
		TotalSpent:        stats.TotalSpent,
		SuccessCount:      int(stats.SuccessCount),
		PendingCount:      int(stats.PendingCount),
		FailedCount:       int(stats.FailedCount),
	}, nil

}

func (s *transactionService) HandlePaymentCallback(ctx context.Context, req *request.PaymentCallbackRequest) error {
	transaction, err := s.transactionRepo.FindByInvoice(ctx, req.InvoiceNumber)
	if err != nil {
		return ErrTransactionNotFound
	}

	// Idempotency check
	if transaction.IsFinal() {
		return nil
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		switch req.Status {
		case "PAID":
			transaction.Status = models.TransactionStatusPaid
			transaction.PaidAt = &req.PaidAt
			transaction.PaymentReference = req.PaymentRef

			go s.processTopUp(ctx, transaction)

		case "EXPIRED", "FAILED", "CANCELLED":
			transaction.Status = models.TransactionStatusFailed
			transaction.FailReason = req.Status
		}

		return tx.Save(transaction).Error
	})

}

func (s *transactionService) CheckPaymentStatus(ctx context.Context, transactionID uuid.UUID) (*response.TransactionResponse, error) {
	transaction, err := s.transactionRepo.FindById(ctx, transactionID)
	if err != nil {
		return nil, ErrTransactionNotFound
	}

	// If still pending, check with payment gateway
	if transaction.IsPending() {
		status, err := s.paymentGateway.CheckStatus(ctx, transaction.PaymentReference)
		if err == nil && status.TransactionStatus == "PAID" {
			now := time.Now()
			transaction.Status = models.TransactionStatusPaid
			transaction.PaidAt = &now
			s.transactionRepo.Update(ctx, transaction)
		}
	}

	return response.ToTransactionResponse(transaction), nil

}

func (s *transactionService) processTopUp(ctx context.Context, transaction *models.Transaction) {
	// Update to processing
	transaction.Status = models.TransactionStatusProcess
	s.transactionRepo.Update(ctx, transaction)

	// TODO: Call game provider API to deliver the item
	// For now, simulate success
	time.Sleep(2 * time.Second)

	now := time.Now()
	transaction.Status = models.TransactionStatusSuccess
	transaction.CompletedAt = &now
	s.transactionRepo.Update(ctx, transaction)
}

func toTransactionDetailResponse(tx *models.Transaction) *response.TransactionDetailResponse {
	return &response.TransactionDetailResponse{
		TransactionResponse: *response.ToTransactionResponse(tx),
		Product:             *response.ToProductResponse(&tx.ProductItem),
		Game:                *response.ToGameResponse(&tx.Game),
		PaymentChannel:      *response.ToPaymentChannelResponse(&tx.PaymentChannel),
	}
}

func (s *transactionService) GetPaymentGateway() payment.Gateway {
	return s.paymentGateway
}

func generateInvoiceNumber() string {
	return fmt.Sprintf("INV%s%06d", time.Now().Format("20060102"), time.Now().UnixNano()%1000000)
}
