package handlers

import (
	"strconv"
	"topup-api/internal/services"
	"topup-api/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GameHandler struct {
	gameService services.GameService
}

func NewGameHandler(gameService *services.GameService) *GameHandler {
	return &GameHandler{
		gameService: *gameService,
	}
}

// GetAllGames godoc
// @Summary Get all games
// @Description Get list of all active games
// @Tags Games
// @Accept json
// @Produce json
// @Param search query string false "Search by name"
// @Success 200 {object} utils.SuccessResponse{data=[]response.GameResponse}
// @Router /games [get]
func (h *GameHandler) GetAllGames(c *gin.Context) {
	search := c.Query("search")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	var games interface{}
	var err error

	if search != "" {
		games, err = h.gameService.SearchGames(c.Request.Context(), search, page, limit)
	} else {
		games, err = h.gameService.GetAllGames(c.Request.Context(), page, limit)
	}

	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, games)
}

func (h *GameHandler) GetGameByCode(c *gin.Context) {
	code := c.Param("code")

	game, err := h.gameService.GetGameByCode(c.Request.Context(), code)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, game)
}

func (h *GameHandler) GetGameByID(c *gin.Context) {
	id := c.Param("id")

	game, err := h.gameService.GetGameByID(c.Request.Context(), uuid.MustParse(id))
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, game)
}

func (h *GameHandler) GetGamesByCategory(c *gin.Context) {
	category := c.Param("category")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	games, err := h.gameService.GetGamesByCategory(c.Request.Context(), category, page, limit)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, games)
}

func (h *GameHandler) GetPopularGames(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	games, err := h.gameService.GetPopularGames(c.Request.Context(), limit)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, games)
}