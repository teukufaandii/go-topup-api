package main

import (
	"log"
	"os"
	"topup-api/config"
	"topup-api/internal/handlers"
	"topup-api/internal/repository"
	"topup-api/internal/routes"
	"topup-api/internal/services"
	"topup-api/pkg/database"
	"topup-api/pkg/imagekit"
	"topup-api/pkg/payment"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env vars")
	}

	cfg := config.Load()

	db, err := database.NewPostgresConn(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	database.AutoMigrate(db)
	database.SeedDatabase(db)
	database.CreateIndexes(db)

	userRepo := repository.NewUserRepository(db)
	gameRepo := repository.NewGameRepository(db)
	productRepo := repository.NewProductRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	channelRepo := repository.NewPaymentChannelRepository(db)

	paymentGateway := payment.NewMidtransGateway(cfg.MidtransServerKey, cfg.MidtransClientKey, cfg.MidtransClientID, cfg.IsProduction())

	ikService := imagekit.NewImageKitService()

	authService := services.NewAuthService(*userRepo, cfg.JWTSecret)
	adminService := services.NewAdminService(*gameRepo)
	gameService := services.NewGameService(*gameRepo, *productRepo)
	productService := services.NewProductService(*productRepo, *gameRepo)
	transactionService := services.NewTransactionService(db, *transactionRepo, *productRepo, *channelRepo, *gameRepo, paymentGateway)
	paymentService := services.NewPaymentService(*channelRepo)

	authHandler := handlers.NewAuthHandler(authService)
	adminHandler := handlers.NewAdminHandler(adminService, ikService)
	gameHandler := handlers.NewGameHandler(&gameService)
	productHandler := handlers.NewProductHandler(productService)
	transactionHandler := handlers.NewTransactionHandler(&transactionService)
	paymentHandler := handlers.NewPaymentHandler(&paymentService, &transactionService)

	router := routes.SetupRouter(
		authHandler,
		adminHandler,
		gameHandler,
		productHandler,
		transactionHandler,
		paymentHandler,
		cfg.JWTSecret,
		cfg.WebhookSecret,
	)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
