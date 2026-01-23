package services

import (
	"context"
	"topup-api/internal/dto/response"
	"topup-api/internal/repository"
)

type CategoryService interface {
	GetCategories(ctx context.Context) ([]response.CategoryResponse, error)
}

type categoryService struct {
	categoryRepo repository.GameCategoryRepository
}

func NewCategoryService(categoryRepo repository.GameCategoryRepository) CategoryService {
	return &categoryService{
		categoryRepo: categoryRepo,
	}
}

func (s *categoryService) GetCategories(ctx context.Context) ([]response.CategoryResponse, error) {
	categories, err := s.categoryRepo.FindAllCategories(ctx)
	if err != nil {
		return nil, err
	}
	var categoryResponses []response.CategoryResponse
	for _, category := range categories {
		categoryResponses = append(categoryResponses, response.CategoryResponse{
			ID:   category.ID,
			Name: category.Name,
			Code: category.Code,
		})
	}
	return categoryResponses, nil
}
