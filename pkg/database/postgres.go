package database

import (
	"fmt"
	"log"
	"time"
	"topup-api/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewPostgresConn(databaseURL string) (*gorm.DB, error) {
	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	db, err := gorm.Open(postgres.Open(databaseURL), config)
	if err != nil {
		return nil, fmt.Errorf("Failed to connect to db: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("Failed to get database instance: %w", err)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetConnMaxIdleTime(1 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("Failed to ping database: %w", err)
	}

	log.Println("Connected to database")
	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	log.Println("Running database migration...")

	err := db.AutoMigrate(
		&models.User{},
		&models.Game{},
		&models.ProductItem{},
		&models.PaymentChannel{},
		&models.Transaction{},
		&models.PaymentLog{},
	)

	if err != nil {
		return fmt.Errorf("Failed to migrate database: %w", err)
	}

	log.Println("Database migration completed")
	return nil
}

func SeedDatabase(db *gorm.DB) error {
	var count int64
	db.Model(&models.Game{}).Count(&count)
	if count > 0 {
		log.Println("Database already seeded, skipping...")
		return nil
	}

	log.Println("Seeding database...")

	// Seed games
	games := []models.Game{
		{
			Name:        "Mobile Legends",
			Code:        "mobile-legends",
			Publisher:   "Moonton",
			Category:    "moba",
			Description: "Top-up Diamond Mobile Legends: Bang Bang",
			Status:      models.GameStatusActive,
			InputFields: []models.GameInputField{
				{
					Name:        "user_id",
					Label:       "User ID",
					Type:        "number",
					Placeholder: "Contoh: 12345678",
					Required:    true,
				},
				{
					Name:        "zone_id",
					Label:       "Zone ID",
					Type:        "number",
					Placeholder: "Contoh: 1234",
					Required:    true,
				},
			},
		},
		{
			Name:        "Free Fire",
			Code:        "free-fire",
			Publisher:   "Garena",
			Category:    "battle-royale",
			Description: "Top-up Diamond Free Fire",
			Status:      models.GameStatusActive,
			InputFields: []models.GameInputField{
				{
					Name:        "player_id",
					Label:       "Player ID",
					Type:        "number",
					Placeholder: "Masukan Player ID",
					Required:    true,
				},
			},
		},
		{
			Name:        "PUBG Mobile",
			Code:        "pubg-mobile",
			Publisher:   "Krafton",
			Category:    "battle-royale",
			Description: "Top-up UC PUBG Mobile",
			Status:      models.GameStatusActive,
			InputFields: []models.GameInputField{
				{
					Name:        "player_id",
					Label:       "Player ID",
					Type:        "number",
					Placeholder: "Masukan Player ID",
					Required:    true,
				},
			},
		},
		{
			Name:        "Genshin Impact",
			Code:        "genshin-impact",
			Publisher:   "miHoYo",
			Category:    "rpg",
			Description: "Top-up Genesis Crystal Genshin Impact",
			Status:      models.GameStatusActive,
			InputFields: []models.GameInputField{
				{
					Name:        "uid",
					Label:       "UID",
					Type:        "number",
					Placeholder: "Masukan UID",
					Required:    true,
				},
				{
					Name:        "server",
					Label:       "Server",
					Type:        "select",
					Placeholder: "Pilih Server",
					Required:    true,
					Options: []models.InputFieldOption{
						{Value: "os_asia", Label: "Asia"},
						{Value: "os_usa", Label: "America"},
						{Value: "os_euro", Label: "Europe"},
						{Value: "os_cht", Label: "TW, HK, MO"},
					},
				},
			},
		},
		{
			Name:        "Valorant",
			Code:        "valorant",
			Publisher:   "Riot Games",
			Category:    "fps",
			Description: "Top-up Valorant Points",
			Status:      models.GameStatusActive,
			InputFields: []models.GameInputField{
				{
					Name:        "riot_id",
					Label:       "Riot ID (Username#Tag)",
					Type:        "text",
					Placeholder: "Contoh: Player#123",
					Required:    true,
				},
			},
		},
	}

	if err := db.Create(&games).Error; err != nil {
		return err
	}

	// Seed payment channels
	channels := []models.PaymentChannel{
		{
			Code:       "bca_va",
			Name:       "BCA Virtual Account",
			Type:       models.ChannelTypeVA,
			Provider:   "midtrans",
			FeeFlat:    4000,
			FeePercent: 0,
			MinAmount:  10000,
			MaxAmount:  50000000,
			Status:     models.ChannelStatusActive,
		},
		{
			Code:       "bni_va",
			Name:       "BNI Virtual Account",
			Type:       models.ChannelTypeVA,
			Provider:   "midtrans",
			FeeFlat:    4000,
			FeePercent: 0,
			MinAmount:  10000,
			MaxAmount:  50000000,
			Status:     models.ChannelStatusActive,
		},
		{
			Code:       "gopay",
			Name:       "GoPay",
			Type:       models.ChannelTypeEwallet,
			Provider:   "midtrans",
			FeeFlat:    0,
			FeePercent: 2,
			MinAmount:  1000,
			MaxAmount:  10000000,
			Status:     models.ChannelStatusActive,
		},
		{
			Code:       "shopeepay",
			Name:       "ShopeePay",
			Type:       models.ChannelTypeEwallet,
			Provider:   "midtrans",
			FeeFlat:    0,
			FeePercent: 2,
			MinAmount:  1000,
			MaxAmount:  10000000,
			Status:     models.ChannelStatusActive,
		},
		{
			Code:       "bri_va",
			Name:       "BRI Virtual Account",
			Type:       models.ChannelTypeVA,
			Provider:   "midtrans",
			FeeFlat:    4000,
			FeePercent: 0,
			MinAmount:  10000,
			MaxAmount:  50000000,
			Status:     models.ChannelStatusActive,
		},
		{
			Code:       "echannel",
			Name:       "Mandiri Bill Payment",
			Type:       models.ChannelTypeVA,
			Provider:   "midtrans",
			FeeFlat:    4000,
			FeePercent: 0,
			MinAmount:  10000,
			MaxAmount:  50000000,
			Status:     models.ChannelStatusActive,
		},
		{
			Code:       "permata_va",
			Name:       "Permata Virtual Account",
			Type:       models.ChannelTypeVA,
			Provider:   "midtrans",
			FeeFlat:    4000,
			FeePercent: 0,
			MinAmount:  10000,
			MaxAmount:  50000000,
			Status:     models.ChannelStatusActive,
		},
	}

	if err := db.Create(&channels).Error; err != nil {
		return err
	}

	products := []models.ProductItem{
		{
			Name:        "UC PUBG Mobile",
			SKU:         "uc-pubg-mobile",
			Description: "Top-up UC PUBG Mobile",
			Price:       10000,
			Status:      models.ProductStatusActive,
			GameID:      games[2].ID,
		},
		{
			Name:        "Genesis Crystal Genshin Impact",
			SKU:         "genesis-crystal-genshin-impact",
			Description: "Top-up Genesis Crystal Genshin Impact",
			Price:       10000,
			Status:      models.ProductStatusActive,
			GameID:      games[3].ID,
		},
	}

	if err := db.Create(&products).Error; err != nil {
		return err
	}

	log.Println("Database seeding completed successfully")
	return nil
}

func CreateIndexes(db *gorm.DB) error {
	log.Println("Creating database indexes...")

	if err := db.Exec(`
        CREATE INDEX IF NOT EXISTS idx_transactions_user_status 
        ON transactions(user_id, status, created_at DESC)
    `).Error; err != nil {
		return err
	}

	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_games_active 
		ON games(status) WHERE status = 'active'
	`).Error; err != nil {
		return err
	}

	return nil
}
