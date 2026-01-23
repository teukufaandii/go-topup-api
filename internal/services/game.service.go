package services

import (
    "context"
    "errors"
    "topup-api/internal/dto/response"
    "topup-api/internal/models"
    "topup-api/internal/repository"

    "github.com/google/uuid"
)

type GameService interface {
    GetAllGames(ctx context.Context, page, limit int) ([]response.GameResponse, int64, error)
    GetGameByCode(ctx context.Context, code string) (*response.GameDetailResponse, error)
    GetGameByID(ctx context.Context, id uuid.UUID) (*response.GameDetailResponse, error)
    SearchGames(ctx context.Context, keyword string, page, limit int) ([]response.GameResponse, int64, error)
    GetGamesByCategory(ctx context.Context, category string, page, limit int) ([]response.GameResponse, int64, error)
    GetPopularGames(ctx context.Context, limit int) ([]response.GameResponse, error)
}

type gameService struct {
    gameRepo    repository.GameRepository
    productRepo repository.ProductRepository
}

func NewGameService(gameRepo repository.GameRepository, productRepo repository.ProductRepository) GameService {
    return &gameService{
        gameRepo:    gameRepo,
        productRepo: productRepo,
    }
}

func (s *gameService) GetAllGames(ctx context.Context, page, limit int) ([]response.GameResponse, int64, error) {
    games, total, err := s.gameRepo.FindAllActive(ctx, page, limit)
    if err != nil {
        return nil, 0, errors.New("failed to fetch games")
    }

    var gameResponses []response.GameResponse
    for _, game := range games {
        gameResponses = append(gameResponses, *response.ToGameResponse(&game))
    }

    return gameResponses, total, nil
}

func (s *gameService) GetGameByCode(ctx context.Context, code string) (*response.GameDetailResponse, error) {
    game, err := s.gameRepo.FindByCode(ctx, code)
    if err != nil {
        return nil, errors.New("game not found")
    }

    if game.Status != models.GameStatusActive {
        return nil, errors.New("game is not available")
    }

    products, err := s.productRepo.FindByGameID(ctx, game.ID)
    if err != nil {
        return nil, errors.New("failed to fetch products")
    }

    return response.ToGameDetailResponse(game, products), nil
}

func (s *gameService) GetGameByID(ctx context.Context, id uuid.UUID) (*response.GameDetailResponse, error) {
    game, err := s.gameRepo.FindById(ctx, id)
    if err != nil {
        return nil, errors.New("game not found")
    }

    products, err := s.productRepo.FindByGameID(ctx, id)
    if err != nil {
        return nil, errors.New("failed to fetch products")
    }

    return response.ToGameDetailResponse(game, products), nil
}

func (s *gameService) SearchGames(ctx context.Context, query string, page, limit int) ([]response.GameResponse, int64, error) {
    games, err := s.gameRepo.Search(ctx, query)
    if err != nil {
        return nil, 0, errors.New("failed to search games")
    }

    total := int64(len(games))
    offset := (page - 1) * limit
    if offset < 0 {
        offset = 0
    }

    var paginatedGames []models.Game
    if offset < int(total) {
        end := offset + limit
        if end > int(total) {
            end = int(total)
        }
        paginatedGames = games[offset:end]
    } else {
        paginatedGames = []models.Game{}
    }

    var gameResponses []response.GameResponse
    for _, game := range paginatedGames {
        gameResponses = append(gameResponses, *response.ToGameResponse(&game))
    }

    return gameResponses, total, nil
}

func (s *gameService) GetGamesByCategory(ctx context.Context, category string, page, limit int) ([]response.GameResponse, int64, error) {
    games, err := s.gameRepo.FindByCategory(ctx, category, page, limit)
    if err != nil {
        return nil, 0, errors.New("failed to fetch games by category")
    }

    total := int64(len(games))
    offset := (page - 1) * limit
    if offset < 0 {
        offset = 0
    }

    var paginatedGames []models.Game
    if offset < int(total) {
        end := offset + limit
        if end > int(total) {
            end = int(total)
        }
        paginatedGames = games[offset:end]
    } else {
        paginatedGames = []models.Game{}
    }

    var gameResponses []response.GameResponse
    for _, game := range paginatedGames {
        gameResponses = append(gameResponses, *response.ToGameResponse(&game))
    }

    return gameResponses, total, nil
}

func (s *gameService) GetPopularGames(ctx context.Context, limit int) ([]response.GameResponse, error) {
    games, err := s.gameRepo.FindByPopular(ctx, limit)
    if err != nil {
        return nil, errors.New("failed to fetch popular games")
    }

    var gameResponses []response.GameResponse
    for _, game := range games {
        gameResponses = append(gameResponses, *response.ToGameResponse(&game))
    }

    return gameResponses, nil
}
