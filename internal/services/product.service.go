package services

import (
	"context"
	"errors"
	"topup-api/internal/dto/response"
	"topup-api/internal/repository"

	"github.com/google/uuid"
)

type ProductService interface {
	GetProductsByGameID(ctx context.Context, gameID uuid.UUID) ([]response.ProductResponse, error)
	GetProductByID(ctx context.Context, id uuid.UUID) (*response.ProductResponse, error)
	GetProductBySKU(ctx context.Context, sku string) (*response.ProductResponse, error)
	GetActiveProducts(ctx context.Context, gameID uuid.UUID) (*response.ProductResponse, error)
}

type productService struct {
	productRepo repository.ProductRepository
	gameRepo    repository.GameRepository
}

func NewProductService(
	productRepo repository.ProductRepository,
	gameRepo repository.GameRepository,
) ProductService {
	return &productService{
		productRepo: productRepo,
		gameRepo:    gameRepo,
	}
}

func (s *productService) GetProductsByGameID(ctx context.Context, gameID uuid.UUID) ([]response.ProductResponse, error) {
	_, err := s.gameRepo.FindById(ctx, gameID)
	if err != nil {
		return nil, errors.New("game not found")
	}

	products, err := s.productRepo.FindByGameID(ctx, gameID)
	if err != nil {
		return nil, errors.New("failed to fetch products")
	}

	var productResponses []response.ProductResponse
	for _, product := range products {
		productResponses = append(productResponses, *response.ToProductResponse(&product))
	}

	return productResponses, nil
}

func (s *productService) GetProductByID(ctx context.Context, id uuid.UUID) (*response.ProductResponse, error) {
	product, err := s.productRepo.FindById(ctx, id)
	if err != nil {
		return nil, errors.New("product not found")
	}

	return response.ToProductResponse(product), nil
}

func (s *productService) GetProductBySKU(ctx context.Context, sku string) (*response.ProductResponse, error) {
	product, err := s.productRepo.FindBySKU(ctx, sku)
	if err != nil {
		return nil, errors.New("product not found")
	}

	return response.ToProductResponse(product), nil
}

func (s *productService) GetActiveProducts(ctx context.Context, gameID uuid.UUID) (*response.ProductResponse, error) {
	product, err := s.productRepo.FindActiveByID(ctx, gameID)
	if err != nil {
		return nil, errors.New("failed to fetch active products")
	}

	return response.ToProductResponse(product), nil
}
