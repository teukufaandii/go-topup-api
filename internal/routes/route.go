package routes

import (
	"topup-api/internal/handlers"
	"topup-api/internal/middlewares"
	"topup-api/internal/websocket"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func SetupRouter(
	authHandler *handlers.AuthHandler,
	adminHandler *handlers.AdminHandler,
	gameHandler *handlers.GameHandler,
	ProductHandler *handlers.ProductHandler,
	transactionHandler *handlers.TransactionHandler,
	paymentHandler *handlers.PaymentHandler,
	categoryHandler *handlers.CategoryHandler,
	jwtSecret string,
	webhookSecret string,
	wsHub *websocket.Hub,
) *gin.Engine {
	r := gin.Default()

	r.Use(middlewares.CORSMiddleware([]string{"*"}))
	r.Use(middlewares.LoggerMiddleware(logrus.New()))
	r.Use(middlewares.RecoveryMiddleware(logrus.New()))
	r.Use(middlewares.RateLimitMiddleware(20, 10))

	r.GET("/health", handlers.HealthCheck)
	r.GET("/ws", websocket.ServeWS(wsHub, jwtSecret))

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)

			authProtected := auth.Group("")
			authProtected.Use(middlewares.AuthMiddleware(jwtSecret))
			{
				authProtected.GET("/profile", authHandler.GetProfile)
				authProtected.GET("/role", authHandler.FetchMyRole)
				authProtected.PUT("/profile", authHandler.UpdateProfile)
				authProtected.POST("/change-password", authHandler.ChangePassword)
				authProtected.POST("/logout", authHandler.Logout)
			}
		}

		admin := v1.Group("/admin")
		admin.Use(middlewares.AdminAuthMiddleware(jwtSecret))
		{
			admin.POST("/games", adminHandler.AddGame)
			admin.PUT("/games/:id", adminHandler.UpdateGame)
			admin.DELETE("/games/:id", adminHandler.DeleteGame)

			admin.GET("/stats", adminHandler.GetAdminStats)
			admin.GET("/transactions", adminHandler.GetAllTransactions)
			admin.PUT("/transactions/:id", adminHandler.UpdateTransactionStatus)

			admin.POST("/categories", adminHandler.AddGameCategory)
			admin.PUT("/categories/:id", adminHandler.UpdateGameCategory)
			admin.DELETE("/categories/:id", adminHandler.DeleteGameCategory)

			admin.POST("/roles", adminHandler.AddRole)
			admin.PUT("/roles/:id", adminHandler.UpdateRole)
			admin.DELETE("/roles/:id", adminHandler.DeleteRole)

			admin.GET("/products", adminHandler.GetAllProducts)
			admin.POST("/products", adminHandler.AddProduct)
			admin.PUT("/products/:id", adminHandler.UpdateProduct)
			admin.DELETE("/products/:id", adminHandler.DeleteProduct)
		}

		games := v1.Group("/games")
		{
			games.GET("", gameHandler.GetAllGames)
			games.GET("/popular", gameHandler.GetPopularGames)
			games.GET("/category/:category", gameHandler.GetGamesByCategory)
			games.GET("/:code", gameHandler.GetGameByCode)
		}

		products := v1.Group("/products")
		{
			products.GET("/game/:game_id", ProductHandler.GetProductsByGameID)
			products.GET("/game/:game_id/active", ProductHandler.GetActiveProducts)
			products.GET("/sku/:sku", ProductHandler.GetProductBySKU)
			products.GET("/:id", ProductHandler.GetProductByID)
		}

		transactions := v1.Group("/transactions")
		{
			transactions.GET("/:invoice", transactionHandler.GetTransactionByInvoice)
			transactions.GET("/status/:id", transactionHandler.CheckStatus)

			transactionProtected := transactions.Group("")
			transactionProtected.Use(middlewares.AuthMiddleware(jwtSecret))
			{
				transactionProtected.GET("", transactionHandler.GetUserTransactions)
				transactionProtected.POST("", transactionHandler.CreateTransaction)
			}
		}

		payment := v1.Group("/payment")
		{
			payment.GET("/channels", paymentHandler.GetActiveChannels)
			payment.GET("/channels/type", paymentHandler.GetChannelsByType)
			payment.GET("/channels/grouped", paymentHandler.GetChannelsGroup)
			payment.GET("/channels/:code", paymentHandler.GetPaymentChannelByCode)
			payment.POST("/calculate-fee", paymentHandler.CalculateFee)

			payment.POST("/callback/midtrans", paymentHandler.HandleMidtransCallback)

			callback := payment.Group("/callback")
			callback.Use(middlewares.WebhookSignatureMiddleware(middlewares.WebhookConfig{
				SecretKey:       webhookSecret,
				SignatureHeader: "X-Callback-Signature",
				HashAlgorithm:   "sha256",
			}))
		}

		category := v1.Group("/categories")
		{
			category.GET("", categoryHandler.GetCategories)
		}

	}

	return r
}
