package middlewares

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"topup-api/pkg/utils"
)

// WebhookConfig holds configuration for webhook signature verification
type WebhookConfig struct {
	SecretKey       string
	SignatureHeader string
	HashAlgorithm   string // "sha256" or "sha512"
}

// WebhookSignatureMiddleware verifies webhook signatures
func WebhookSignatureMiddleware(config WebhookConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		signature := c.GetHeader(config.SignatureHeader)
		if signature == "" {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse{
				Success: false,
				Error:   "Missing signature",
				Code:    "UNAUTHORIZED",
			})
			c.Abort()
			return
		}

		// Read body
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, utils.ErrorResponse{
				Success: false,
				Error:   "Invalid request body",
				Code:    "BAD_REQUEST",
			})
			c.Abort()
			return
		}

		// Restore body for downstream handlers
		c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

		// Calculate expected signature
		var h hash.Hash
		switch config.HashAlgorithm {
		case "sha512":
			h = hmac.New(sha512.New, []byte(config.SecretKey))
		default:
			h = hmac.New(sha256.New, []byte(config.SecretKey))
		}
		h.Write(body)
		expectedSignature := hex.EncodeToString(h.Sum(nil))

		// Compare signatures
		if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
			c.JSON(http.StatusUnauthorized, utils.ErrorResponse{
				Success: false,
				Error:   "Invalid signature",
				Code:    "UNAUTHORIZED",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// MidtransSignatureMiddleware specifically for Midtrans webhook
func MidtransSignatureMiddleware(serverKey string) gin.HandlerFunc {
	return WebhookSignatureMiddleware(WebhookConfig{
		SecretKey:       serverKey,
		SignatureHeader: "X-Midtrans-Signature",
		HashAlgorithm:   "sha512",
	})
}

// TripaySignatureMiddleware for Tripay callback
func TripaySignatureMiddleware(privateKey string) gin.HandlerFunc {
	return WebhookSignatureMiddleware(WebhookConfig{
		SecretKey:       privateKey,
		SignatureHeader: "X-Callback-Signature",
		HashAlgorithm:   "sha256",
	})
}
