package handlers

import (
	"strconv"

	"topup-api/internal/dto/request"
	"topup-api/internal/middlewares"
	"topup-api/internal/services"
	"topup-api/pkg/utils"
	"topup-api/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TransactionHandler struct {
	transactionService services.TransactionService
}

func NewTransactionHandler(transactionService *services.TransactionService) *TransactionHandler {
	return &TransactionHandler{transactionService: *transactionService}
}

// CreateTransaction godoc
// @Summary Create new transaction
// @Description Create a new top-up order
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body request.CreateTransactionRequest true "Transaction data"
// @Success 201 {object} utils.SuccessResponse{data=response.TransactionResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	userUUID, ok := middlewares.GetUserID(c)
	if !ok {
		c.JSON(401, utils.ErrorResponse{
			Success: false,
			Error:   "Unauthorized: Invalid User Context",
			Code:    "UNAUTHORIZED",
		})
		return
	}

	var req request.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := validator.Validate(req); err != nil {
		utils.ValidationError(c, err)
		return
	}

	result, err := h.transactionService.CreateOrder(c.Request.Context(), userUUID, &request.CreateTransactionRequest{
		ProductItemID: req.ProductItemID,
		ChannelCode:   req.ChannelCode,
		PlayerID:      req.PlayerID,
		ServerID:      req.ServerID,
		CustomerName:  req.CustomerName,
		CustomerEmail: req.CustomerEmail,
		CustomerPhone: req.CustomerPhone,
	})

	if err != nil {
		switch err {
		case services.ErrProductNotFound:
			utils.NotFound(c, "Product not found")
		case services.ErrProductNotAvailable:
			utils.BadRequest(c, "Product is not available")
		case services.ErrChannelNotFound:
			utils.NotFound(c, "Payment channel not found")
		case services.ErrChannelNotAvailable:
			utils.BadRequest(c, "Payment channel is not available")
		default:
			utils.InternalError(c, err.Error())
		}
		return
	}

	utils.Created(c, result)
}

// GetUserTransactions godoc
// @Summary Get user transactions
// @Description Get list of user's transactions with pagination
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} utils.PaginatedResponse
// @Router /transactions [get]
func (h *TransactionHandler) GetUserTransactions(c *gin.Context) {
	userUUID, ok := middlewares.GetUserID(c)
	if !ok {
		c.JSON(401, utils.ErrorResponse{
			Success: false,
			Error:   "Unauthorized: Invalid User Context",
			Code:    "UNAUTHORIZED",
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	if c.Query("start_date") != "" && c.Query("end_date") == "" {
		utils.BadRequest(c, "End date is required")
		return
	}
	if c.Query("end_date") != "" && c.Query("start_date") == "" {
		utils.BadRequest(c, "Start date is required")
		return
	}

	transactions, total, err := h.transactionService.GetUserTransactions(c.Request.Context(), userUUID, &request.TransactionFilterRequest{
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
		Page:      page,
		Limit:     limit,
		Status:    c.Query("status"),
	})

	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Paginated(c, transactions, page, limit, total)
}

// CheckStatus godoc
// @Summary Check transaction status
// @Description Check payment status of a transaction
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Transaction ID"
// @Success 200 {object} utils.SuccessResponse{data=response.StatusResponse}
// @Router /transactions/{id}/status [get]
func (h *TransactionHandler) CheckStatus(c *gin.Context) {
	txID := c.Param("id")

	txUUID, err := uuid.Parse(txID)
	if err != nil {
		utils.BadRequest(c, "Invalid transaction ID")
		return
	}

	status, err := h.transactionService.CheckPaymentStatus(c.Request.Context(), txUUID)
	if err != nil {
		utils.NotFound(c, "Transaction not found")
		return
	}

	utils.Success(c, status)
}

func (h *TransactionHandler) GetTransactionByInvoice(c *gin.Context) {
	invoice := c.Param("invoice")

	transaction, err := h.transactionService.GetTransactionByInvoice(c.Request.Context(), invoice)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, transaction)
}
