package handlers

import (
	"topup-api/internal/services"
	"topup-api/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProductHandler struct {
	productService services.ProductService
}

func NewProductHandler(productService services.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

func (h *ProductHandler) GetProductsByGameID(c *gin.Context) {
	gameIDStr := c.Param("game_id")
	gameID, err := uuid.Parse(gameIDStr)
	if err != nil {
		utils.BadRequest(c, "Invalid game ID")
		return
	}

	products, err := h.productService.GetProductsByGameID(c.Request.Context(), gameID)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, products)
}

func (h *ProductHandler) GetProductByID(c *gin.Context) {
	productIDStr := c.Param("product_id")
	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		utils.BadRequest(c, "Invalid product ID")
		return
	}

	product, err := h.productService.GetProductByID(c.Request.Context(), productID)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, product)
}

func (h *ProductHandler) GetActiveProducts(c *gin.Context) {
	gameIDStr := c.Param("game_id")
	gameID, err := uuid.Parse(gameIDStr)
	if err != nil {
		utils.BadRequest(c, "Invalid game ID")
		return
	}

	products, err := h.productService.GetActiveProducts(c.Request.Context(), gameID)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, products)
}

func (h *ProductHandler) GetProductBySKU(c *gin.Context) {
	sku := c.Param("sku")

	product, err := h.productService.GetProductBySKU(c.Request.Context(), sku)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, product)
}
