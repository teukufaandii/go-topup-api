package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"
	"topup-api/internal/dto/request"
	"topup-api/internal/services"
	"topup-api/pkg/payment"
	"topup-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	paymentService     services.PaymentService
	transactionService services.TransactionService
}

func NewPaymentHandler(
	paymentService *services.PaymentService,
	transactionService *services.TransactionService,
) *PaymentHandler {
	return &PaymentHandler{
		paymentService:     *paymentService,
		transactionService: *transactionService,
	}
}

// GetActiveChannels godoc
// @Summary Get payment channels
// @Description Get list of active payment channels
// @Tags Payments
// @Accept json
// @Produce json
// @Success 200 {object} utils.SuccessResponse{data=[]response.PaymentChannelResponse}
// @Router /payment-channels [get]
func (h *PaymentHandler) GetActiveChannels(c *gin.Context) {
	channels, err := h.paymentService.GetPaymentChannels(c.Request.Context())
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, channels)
}

func (h *PaymentHandler) GetPaymentChannelByCode(c *gin.Context) {
	code := c.Param("code")

	channel, err := h.paymentService.GetPaymentChannelByCode(c.Request.Context(), code)

	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, channel)
}

func (h *PaymentHandler) GetChannelsByType(c *gin.Context) {
	typeParam := c.Param("type")

	channels, err := h.paymentService.GetChannelsByType(c.Request.Context(), typeParam)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, channels)
}

func (h *PaymentHandler) GetChannelsGroup(c *gin.Context) {
	channels, err := h.paymentService.GetChannelsGroup(c.Request.Context())
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, channels)
}

func (h *PaymentHandler) CalculateFee(c *gin.Context) {
	channelCode := c.Param("code")
	amount := c.Param("amount")

	amountFloat, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	fee, err := h.paymentService.CalculateFee(c.Request.Context(), channelCode, amountFloat)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, fee)
}

// HandleCallback godoc
// @Summary Payment callback
// @Description Handle payment callback from gateway
// @Tags Webhooks
// @Accept json
// @Produce json
// @Param request body request.PaymentCallbackRequest true "Callback data"
// @Success 200 {object} map[string]string
// @Failure 401 {object} utils.ErrorResponse
// @Router /webhook/payment/callback [post]
func (h *PaymentHandler) HandleCallback(c *gin.Context) {
	var req request.PaymentCallbackRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		// Log the error but return OK to prevent retries
		c.JSON(http.StatusOK, gin.H{
			"status":  "ERROR",
			"message": "Invalid request body",
		})
		return
	}

	err := h.transactionService.HandlePaymentCallback(c.Request.Context(), &request.PaymentCallbackRequest{
		MerchantRef:   req.MerchantRef,
		PaymentRef:    req.PaymentRef,
		InvoiceNumber: req.InvoiceNumber,
		Status:        req.Status,
		Amount:        req.Amount,
		PaidAt:        req.PaidAt,
		Signature:     req.Signature,
	})

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ERROR",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "OK",
		"message": "Callback processed successfully",
	})
}

// HandleNotification godoc
// @Summary Payment notification
// @Description Handle payment notification from gateway
// @Tags Webhooks
// @Accept json
// @Produce json
// @Param request body request.PaymentNotificationRequest true "Notification data"
// @Success 200 {object} map[string]string
// @Router /webhook/payment/notify [post]
func (h *PaymentHandler) HandleNotification(c *gin.Context) {
	var req request.PaymentNotificationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"status": "ERROR"})
		return
	}

	// Process notification asynchronously
	go func() {
		callbackReq := &request.PaymentCallbackRequest{
			PaymentRef: req.Reference,
		}
		_ = h.transactionService.HandlePaymentCallback(c.Request.Context(), callbackReq)
	}()

	c.JSON(http.StatusOK, gin.H{"status": "OK"})
}

// HandleMidtransCallback handles Midtrans payment callback
func (h *PaymentHandler) HandleMidtransCallback(c *gin.Context) {
	gateway, ok := h.transactionService.GetPaymentGateway().(*payment.MidtransGateway)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Invalid payment gateway"})
		return
	}

	// Use the Midtrans notification handler
	payment.HandleMidtransNotification(
		c,
		gateway,
		func(ctx context.Context, notification payment.MidtransNotification) error {
			// On success
			return h.transactionService.HandlePaymentCallback(ctx, &request.PaymentCallbackRequest{
				MerchantRef:   notification.MerchantID,
				PaymentRef:    notification.TransactionID,
				InvoiceNumber: notification.OrderID,
				Status:        "PAID",
				Amount:        parseAmount(notification.GrossAmount),
				PaidAt:        parseTime(notification.SettlementTime),
				Signature:     notification.SignatureKey,
			})
		},
		func(ctx context.Context, notification payment.MidtransNotification) error {
			// On failed
			return h.transactionService.HandlePaymentCallback(ctx, &request.PaymentCallbackRequest{
				MerchantRef:   notification.MerchantID,
				PaymentRef:    notification.TransactionID,
				InvoiceNumber: notification.OrderID,
				Status:        "FAILED",
				Amount:        parseAmount(notification.GrossAmount),
				Signature:     notification.SignatureKey,
			})
		},
		func(ctx context.Context, notification payment.MidtransNotification) error {
			// On pending
			return h.transactionService.HandlePaymentCallback(ctx, &request.PaymentCallbackRequest{
				MerchantRef:   notification.MerchantID,
				PaymentRef:    notification.TransactionID,
				InvoiceNumber: notification.OrderID,
				Status:        "PENDING",
				Amount:        parseAmount(notification.GrossAmount),
				Signature:     notification.SignatureKey,
			})
		},
	)
}

// Helper functions
func parseAmount(amountStr string) float64 {
	// Parse gross_amount string to float64
	var amount float64
	fmt.Sscanf(amountStr, "%f", &amount)
	return amount
}

func parseTime(timeStr string) time.Time {
	// Parse settlement_time
	t, _ := time.Parse("2006-01-02 15:04:05", timeStr)
	return t
}
