package services

import (
	"context"
	"topup-api/internal/dto/request"
	"topup-api/internal/models"
	"topup-api/internal/repository"

	"github.com/google/uuid"
)

type AdminService interface {
	AddGame(ctx context.Context, req request.AddGameRequest) error
	UpdateGame(ctx context.Context, id uuid.UUID, req request.AddGameRequest) error
	DeleteGame(ctx context.Context, id uuid.UUID) error
}

type adminService struct {
	gameRepo repository.GameRepository
}

func NewAdminService(gameRepo repository.GameRepository) AdminService {
	return &adminService{
		gameRepo: gameRepo,
	}
}

func (s *adminService) AddGame(ctx context.Context, req request.AddGameRequest) error {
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
		Category:    req.Category,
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
	game.Category = req.Category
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
