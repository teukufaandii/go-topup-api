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
	"topup-api/internal/websocket"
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
	GetUserTransactions(ctx context.Context, userID uuid.UUID, filter *request.TransactionFilterRequest) ([]response.TransactionResponse, int64, error)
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
	wsHub           *websocket.Hub
	paymentGateway  payment.Gateway
}

func NewTransactionService(
	db *gorm.DB,
	transactionRepo repository.TransactionRepository,
	productRepo repository.ProductRepository,
	channelRepo repository.PaymentChannelRepository,
	gameRepo repository.GameRepository,
	paymentGateway payment.Gateway,
	wsHub *websocket.Hub,
) TransactionService {
	return &transactionService{
		db:              db,
		transactionRepo: transactionRepo,
		productRepo:     productRepo,
		channelRepo:     channelRepo,
		gameRepo:        gameRepo,
		paymentGateway:  paymentGateway,
		wsHub:           wsHub,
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

	resp := response.ToTransactionResponse(transaction)

	s.wsHub.BroadcastToUser(userID.String(), "transaction_created", map[string]interface{}{
		"transaction": resp,
	})

	return resp, nil
}

func (s *transactionService) GetTransactionByInvoice(ctx context.Context, invoice string) (*response.TransactionResponse, error) {
	transaction, err := s.transactionRepo.FindByInvoice(ctx, invoice)
	if err != nil {
		return nil, err
	}

	return response.ToTransactionResponse(transaction), nil
}

func (s *transactionService) GetUserTransactions(ctx context.Context, userID uuid.UUID, filter *request.TransactionFilterRequest) ([]response.TransactionResponse, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 10
	}

	transactions, total, err := s.transactionRepo.FindByUserIDWithFilter(ctx, userID, filter)
	if err != nil {
		return nil, 0, errors.New("failed to fetch transactions")
	}

	var responses []response.TransactionResponse
	for _, tx := range transactions {
		responses = append(responses, *response.ToTransactionResponse(&tx))
	}

	return responses, total, nil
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
	err = s.transactionRepo.Update(ctx, transaction)
	if err == nil {
		s.wsHub.BroadcastToUser(transaction.UserID.String(), "transaction_updated", map[string]interface{}{
			"transaction": response.ToTransactionResponse(transaction),
		})
	}
	return err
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

	if transaction.IsFinal() {
		return nil
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		switch req.Status {
		case "PAID":
			transaction.Status = models.TransactionStatusPaid
			transaction.PaidAt = &req.PaidAt
			transaction.PaymentReference = req.PaymentRef

			if transaction.GameID != uuid.Nil {
				if err := s.gameRepo.IncrementTotalSold(ctx, transaction.GameID); err != nil {
					fmt.Printf("Failed to update game total sold: %v\n", err)
				}
			}

			s.wsHub.BroadcastToUser(transaction.UserID.String(), "transaction_updated", map[string]interface{}{
				"transaction": response.ToTransactionResponse(transaction),
			})

			go s.processTopUp(context.Background(), transaction)

		case "EXPIRED", "FAILED", "CANCELLED":
			transaction.Status = models.TransactionStatusFailed
			transaction.FailReason = req.Status

			s.wsHub.BroadcastToUser(transaction.UserID.String(), "transaction_updated", map[string]interface{}{
				"transaction": response.ToTransactionResponse(transaction),
			})
		}

		return tx.Save(transaction).Error
	})

}

func (s *transactionService) CheckPaymentStatus(ctx context.Context, transactionID uuid.UUID) (*response.TransactionResponse, error) {
	transaction, err := s.transactionRepo.FindById(ctx, transactionID)
	if err != nil {
		return nil, ErrTransactionNotFound
	}

	if transaction.IsPending() {
		status, err := s.paymentGateway.CheckStatus(ctx, transaction.PaymentReference)
		if err == nil && status.TransactionStatus == "PAID" {
			now := time.Now()
			transaction.Status = models.TransactionStatusPaid
			transaction.PaidAt = &now
			s.transactionRepo.Update(ctx, transaction)

			s.wsHub.BroadcastToUser(transaction.UserID.String(), "transaction_updated", map[string]interface{}{
				"transaction": response.ToTransactionResponse(transaction),
			})

			go s.processTopUp(context.Background(), transaction)
		}
	}

	return response.ToTransactionResponse(transaction), nil
}

func (s *transactionService) processTopUp(ctx context.Context, transaction *models.Transaction) {
	transaction.Status = models.TransactionStatusProcess
	s.transactionRepo.Update(ctx, transaction)

	s.wsHub.BroadcastToUser(transaction.UserID.String(), "transaction_updated", map[string]interface{}{
		"transaction": response.ToTransactionResponse(transaction),
	})

	time.Sleep(2 * time.Second)

	now := time.Now()
	transaction.Status = models.TransactionStatusSuccess
	transaction.CompletedAt = &now
	s.transactionRepo.Update(ctx, transaction)

	s.wsHub.BroadcastToUser(transaction.UserID.String(), "transaction_updated", map[string]interface{}{
		"transaction": response.ToTransactionResponse(transaction),
	})
}

func (s *transactionService) GetPaymentGateway() payment.Gateway {
	return s.paymentGateway
}

func generateInvoiceNumber() string {
	return fmt.Sprintf("INV%s%06d", time.Now().Format("20060102"), time.Now().UnixNano()%1000000)
}
