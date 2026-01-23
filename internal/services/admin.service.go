package services

import (
	"context"
	"errors"
	"strings"
	"topup-api/internal/dto/request"
	"topup-api/internal/dto/response"
	"topup-api/internal/models"
	"topup-api/internal/repository"
	"topup-api/internal/websocket"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

type AdminService interface {
	AddGame(ctx context.Context, req request.AddGameRequest) error
	UpdateGame(ctx context.Context, id uuid.UUID, req request.AddGameRequest) error
	DeleteGame(ctx context.Context, id uuid.UUID) error

	GetAdminStats(ctx context.Context) (*response.AdminStatsResponse, error)
	GetAllTransactions(ctx context.Context) ([]response.TransactionResponse, error)
	UpdateTransactionStatus(ctx context.Context, id uuid.UUID, statusStr string) error

	AddGameCategory(ctx context.Context, req request.AddGameCategoryRequest) error
	UpdateGameCategory(ctx context.Context, id uuid.UUID, req request.AddGameCategoryRequest) error
	DeleteGameCategory(ctx context.Context, id uuid.UUID) error

	AddRole(ctx context.Context, req request.AddRoleRequest) error
	UpdateRole(ctx context.Context, id uuid.UUID, req request.AddRoleRequest) error
	DeleteRole(ctx context.Context, id uuid.UUID) error

	GetAllProducts(ctx context.Context) ([]response.ProductResponse, error)
	AddProduct(ctx context.Context, req request.AddProductRequest) error
	UpdateProduct(ctx context.Context, id uuid.UUID, req request.AddProductRequest) error
	DeleteProduct(ctx context.Context, id uuid.UUID) error
}

type adminService struct {
	gameRepo         repository.GameRepository
	userRepo         repository.UserRepository
	transactionRepo  repository.TransactionRepository
	gameCategoryRepo repository.GameCategoryRepository
	roleRepo         repository.RoleRepository
	productRepo      repository.ProductRepository
	wsHub            *websocket.Hub
}

func NewAdminService(
	gameRepo repository.GameRepository,
	userRepo repository.UserRepository,
	transactionRepo repository.TransactionRepository,
	gameCategoryRepo repository.GameCategoryRepository,
	roleRepo repository.RoleRepository,
	productRepo repository.ProductRepository,
	wsHub *websocket.Hub,
) AdminService {
	return &adminService{
		gameRepo:         gameRepo,
		userRepo:         userRepo,
		transactionRepo:  transactionRepo,
		gameCategoryRepo: gameCategoryRepo,
		roleRepo:         roleRepo,
		productRepo:      productRepo,
		wsHub:            wsHub,
	}
}

func (s *adminService) AddGame(ctx context.Context, req request.AddGameRequest) error {
	category, err := s.gameRepo.FindCategoryByCode(ctx, req.Category)
	if err != nil {
		return errors.New("invalid category code")
	}

	var inputFields []models.GameInputField

	for _, fieldReq := range req.InputFields {
		var options []models.InputFieldOption
		if len(fieldReq.Options) > 0 {
			for _, optReq := range fieldReq.Options {
				options = append(options, models.InputFieldOption{
					Value: optReq.Value,
					Label: optReq.Label,
				})
			}
		}

		inputFields = append(inputFields, models.GameInputField{
			Name:        fieldReq.Name,
			Label:       fieldReq.Label,
			Type:        fieldReq.Type,
			Placeholder: fieldReq.Placeholder,
			Required:    fieldReq.Required,
			Options:     options,
		})
	}

	game := models.Game{
		Name:        req.Name,
		Code:        req.Code,
		Publisher:   req.Publisher,
		CategoryID:  category.ID,
		Category:    *category,
		Description: req.Description,
		IconURL:     req.IconURL,
		BannerURL:   req.BannerURL,
		Status:      models.GameStatus(req.Status),
		SortOrder:   req.SortOrder,
		InputFields: inputFields,
	}

	if game.Status == "" {
		game.Status = models.GameStatusActive
	}

	if err := s.gameRepo.Create(ctx, &game); err != nil {
		return err
	}

	return nil
}

func (s *adminService) UpdateGame(ctx context.Context, id uuid.UUID, req request.AddGameRequest) error {
	game, err := s.gameRepo.FindById(ctx, id)
	if err != nil {
		return err
	}

	category, err := s.gameRepo.FindCategoryByCode(ctx, req.Category)
	if err != nil {
		return errors.New("invalid category code")
	}

	var inputFields []models.GameInputField
	for _, fieldReq := range req.InputFields {
		var options []models.InputFieldOption
		if len(fieldReq.Options) > 0 {
			for _, optReq := range fieldReq.Options {
				options = append(options, models.InputFieldOption{
					Value: optReq.Value,
					Label: optReq.Label,
				})
			}
		}
		inputFields = append(inputFields, models.GameInputField{
			Name:        fieldReq.Name,
			Label:       fieldReq.Label,
			Type:        fieldReq.Type,
			Placeholder: fieldReq.Placeholder,
			Required:    fieldReq.Required,
			Options:     options,
		})
	}

	game.Name = req.Name
	game.Code = req.Code
	game.Publisher = req.Publisher
	game.CategoryID = category.ID
	game.Category = *category
	game.Description = req.Description
	game.Status = models.GameStatus(req.Status)
	game.SortOrder = req.SortOrder
	game.InputFields = inputFields

	if req.IconURL != "" {
		game.IconURL = req.IconURL
	}
	if req.BannerURL != "" {
		game.BannerURL = req.BannerURL
	}

	return s.gameRepo.Update(ctx, game)
}

func (s *adminService) DeleteGame(ctx context.Context, id uuid.UUID) error {
	_, err := s.gameRepo.FindById(ctx, id)
	if err != nil {
		return err
	}

	return s.gameRepo.Delete(ctx, id)
}

func (s *adminService) GetAdminStats(ctx context.Context) (*response.AdminStatsResponse, error) {
	var (
		totalUsers int64
		txStats    *repository.TransactionDashboardStats
		g          errgroup.Group
	)

	g.Go(func() error {
		var err error
		totalUsers, err = s.userRepo.GetAdminStatsUser(ctx)
		return err
	})

	g.Go(func() error {
		var err error
		txStats, err = s.transactionRepo.GetDashboardStats(ctx)
		return err
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return &response.AdminStatsResponse{
		TotalUsers:          int(totalUsers),
		TotalTransactions:   int(txStats.TotalTransactions),
		TotalRevenue:        txStats.TotalRevenue,
		PendingTransactions: int(txStats.PendingTransactions),
	}, nil
}

func (s *adminService) GetAllTransactions(ctx context.Context) ([]response.TransactionResponse, error) {
	transactions, err := s.transactionRepo.GetAllTransactions(ctx)
	if err != nil {
		return nil, err
	}

	var transactionResponses []response.TransactionResponse
	for _, transaction := range transactions {
		transactionResponses = append(transactionResponses, *response.ToTransactionResponse(&transaction))
	}

	return transactionResponses, nil
}

func (s *adminService) UpdateTransactionStatus(ctx context.Context, id uuid.UUID, statusStr string) error {
	var status models.TransactionStatus
	switch statusStr {
	case "success":
		status = models.TransactionStatusSuccess
	case "failed":
		status = models.TransactionStatusFailed
	case "pending":
		status = models.TransactionStatusPending
	case "processing":
		status = models.TransactionStatusProcess
	case "paid":
		status = models.TransactionStatusPaid
	case "cancelled":
		status = models.TransactionStatusCancelled
	default:
		return errors.New("invalid status")
	}

	transaction, err := s.transactionRepo.FindById(ctx, id)
	if err != nil {
		return ErrTransactionNotFound
	}

	if err := s.transactionRepo.UpdateStatus(ctx, transaction.ID, status); err != nil {
		return err
	}

	updatedTx, _ := s.transactionRepo.FindById(ctx, id)

	s.wsHub.BroadcastToUser(updatedTx.UserID.String(), "transaction_status_changed", map[string]interface{}{
		"transaction":    response.ToTransactionResponse(updatedTx),
		"previousStatus": string(transaction.Status),
	})

	return nil
}

func (s *adminService) AddGameCategory(ctx context.Context, req request.AddGameCategoryRequest) error {
	code := strings.ToLower(strings.ReplaceAll(req.Name, " ", "-"))

	category := models.GameCategory{
		Name: req.Name,
		Code: code,
	}

	return s.gameCategoryRepo.Create(ctx, &category)
}

func (s *adminService) UpdateGameCategory(ctx context.Context, id uuid.UUID, req request.AddGameCategoryRequest) error {
	category, err := s.gameCategoryRepo.FindById(ctx, id)
	if err != nil {
		return err
	}

	code := strings.ToLower(strings.ReplaceAll(req.Name, " ", "-"))

	category.Name = req.Name
	category.Code = code

	return s.gameCategoryRepo.Update(ctx, category)
}

func (s *adminService) DeleteGameCategory(ctx context.Context, id uuid.UUID) error {
	_, err := s.gameCategoryRepo.FindById(ctx, id)
	if err != nil {
		return err
	}

	return s.gameCategoryRepo.Delete(ctx, id)
}

func (s *adminService) AddRole(ctx context.Context, req request.AddRoleRequest) error {
	code := strings.ToLower(strings.ReplaceAll(req.Name, " ", "-"))

	role := models.Role{
		Name: req.Name,
		Code: code,
	}

	return s.roleRepo.Create(ctx, &role)
}

func (s *adminService) UpdateRole(ctx context.Context, id uuid.UUID, req request.AddRoleRequest) error {
	role, err := s.roleRepo.FindById(ctx, id)
	if err != nil {
		return err
	}

	code := strings.ToLower(strings.ReplaceAll(req.Name, " ", "-"))

	role.Name = req.Name
	role.Code = code

	return s.roleRepo.Update(ctx, role)
}

func (s *adminService) DeleteRole(ctx context.Context, id uuid.UUID) error {
	_, err := s.roleRepo.FindById(ctx, id)
	if err != nil {
		return err
	}

	return s.roleRepo.Delete(ctx, id)
}

func (s *adminService) AddProduct(ctx context.Context, req request.AddProductRequest) error {
	game, err := s.gameRepo.FindById(ctx, req.GameID)
	if err != nil {
		return errors.New("game not found")
	}

	product := models.ProductItem{
		GameID:        game.ID,
		SKU:           req.SKU,
		Name:          req.Name,
		Description:   req.Description,
		Denomination:  req.Denomination,
		Price:         req.Price,
		OriginalPrice: req.OriginalPrice,
		IconURL:       req.IconURL,
		Status:        models.ProductStatus(req.Status),
		SortOrder:     req.SortOrder,
		ProviderCode:  req.ProviderCode,
		ProviderSKU:   req.ProviderSKU,
	}

	if product.Status == "" {
		product.Status = models.ProductStatusActive
	}

	return s.productRepo.Create(ctx, &product)
}

func (s *adminService) UpdateProduct(ctx context.Context, id uuid.UUID, req request.AddProductRequest) error {
	product, err := s.productRepo.FindById(ctx, id)
	if err != nil {
		return err
	}

	if req.GameID != uuid.Nil {
		_, err := s.gameRepo.FindById(ctx, req.GameID)
		if err != nil {
			return errors.New("game not found")
		}
		product.GameID = req.GameID
	}

	product.SKU = req.SKU
	product.Name = req.Name
	product.Description = req.Description
	product.Denomination = req.Denomination
	product.Price = req.Price
	product.OriginalPrice = req.OriginalPrice
	product.Status = models.ProductStatus(req.Status)
	product.SortOrder = req.SortOrder
	product.ProviderCode = req.ProviderCode
	product.ProviderSKU = req.ProviderSKU

	if req.IconURL != "" {
		product.IconURL = req.IconURL
	}

	return s.productRepo.Update(ctx, product)
}

func (s *adminService) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	_, err := s.productRepo.FindById(ctx, id)
	if err != nil {
		return err
	}
	return s.productRepo.Delete(ctx, id)
}

func (s *adminService) GetAllProducts(ctx context.Context) ([]response.ProductResponse, error) {
	products, err := s.productRepo.FindAll(ctx, 0, 0)
	if err != nil {
		return nil, err
	}

	var productResponses []response.ProductResponse
	for _, p := range products {
		productResponses = append(productResponses, *response.ToProductResponse(&p))
	}
	return productResponses, nil
}
