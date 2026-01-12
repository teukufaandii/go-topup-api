# Top-Up Game API

A robust Go-based REST API for game top-up services with integrated payment processing. Built with Gin framework, PostgreSQL, Redis, and Midtrans payment gateway.

## Features

- 🔐 **Authentication & Authorization**: JWT-based user authentication with secure token management
- 🎮 **Game Management**: Comprehensive game catalog with categories and active games
- 🛒 **Product Management**: Game-specific products with pricing and availability
- 💳 **Payment Integration**: Midtrans payment gateway with multiple channels (QRIS, bank transfer, e-wallets)
- 📊 **Transaction Management**: Complete order lifecycle from creation to completion
- 🔄 **Webhook Handling**: Secure payment notification processing
- 📈 **Rate Limiting**: Built-in rate limiting for API protection
- 🏥 **Health Monitoring**: Health check endpoints for system monitoring

## Tech Stack

- **Language**: Go 1.25+
- **Framework**: Gin Web Framework
- **Database**: PostgreSQL with GORM
- **Cache**: Redis
- **Payment Gateway**: Midtrans
- **Containerization**: Docker & Docker Compose
- **Hot Reload**: Air
- **Documentation**: Swagger/OpenAPI

## Development Setup

### Prerequisites

- Docker and Docker Compose
- Go 1.25+ (for local development)
- Make
- Git

### Quick Start with Docker (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd topup-api
   ```

2. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

3. **Start development environment with hot reload**
   ```bash
   make docker-dev
   ```
   Or directly:
   ```bash
   docker-compose up --build
   ```

4. **The API will be available at**: `http://localhost:8080`

### Local Development Setup

1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Set up PostgreSQL and Redis**
   ```bash
   # Using Docker
   docker run -d --name postgres -p 5432:5432 -e POSTGRES_PASSWORD=postgres postgres:16
   docker run -d --name redis -p 6379:6379 redis:7
   ```

3. **Run database migrations**
   ```bash
   go run cmd/api/main.go # This will auto-migrate
   ```

4. **Run with hot reload**
   ```bash
   make run-hot
   # or
   air
   ```

## Environment Variables

Create a `.env` file in the root directory:

```env
# Server Configuration
PORT=8080
ENVIRONMENT=development

# Database
DATABASE_URL=postgres://postgres:postgres@db:5432/topup_game?sslmode=disable
DATABASE_MAX_CONN=25
DATABASE_MAX_IDLE=5

# Redis
REDIS_URL=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=24h

# Midtrans Payment Gateway
MIDTRANS_SERVER_KEY=your-midtrans-server-key
MIDTRANS_CLIENT_KEY=your-midtrans-client-key
MIDTRANS_CLIENT_ID=your-midtrans-client-id

# Webhook Security
WEBHOOK_SECRET=your-webhook-secret

# Rate Limiting
RATE_LIMIT_RPS=10
RATE_LIMIT_BURST=100

# CORS
ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8080
```

## API Documentation

### Authentication Endpoints

- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh access token
- `GET /api/v1/auth/profile` - Get user profile
- `PUT /api/v1/auth/profile` - Update user profile
- `POST /api/v1/auth/change-password` - Change password
- `POST /api/v1/auth/logout` - Logout user

### Game Endpoints

- `GET /api/v1/games` - List all games
- `GET /api/v1/games/popular` - Get popular games
- `GET /api/v1/games/category/:category` - Games by category
- `GET /api/v1/games/:code` - Game details by code

### Product Endpoints

- `GET /api/v1/products/game/:game_id` - Products for a game
- `GET /api/v1/products/game/:game_id/active` - Active products
- `GET /api/v1/products/sku/:sku` - Product by SKU
- `GET /api/v1/products/:id` - Product details

### Transaction Endpoints

- `GET /api/v1/transactions` - User's transactions (authenticated)
- `GET /api/v1/transactions/:id` - Transaction details
- `GET /api/v1/transactions/:id/status` - Transaction status
- `POST /api/v1/transactions` - Create new transaction (authenticated)

### Payment Endpoints

- `GET /api/v1/payment/channels` - Available payment channels
- `GET /api/v1/payment/channels/type` - Channels by type
- `GET /api/v1/payment/channels/grouped` - Grouped channels
- `GET /api/v1/payment/channels/:code` - Channel details
- `POST /api/v1/payment/calculate-fee` - Calculate payment fees

### System Endpoints

- `GET /health` - Health check

## Project Structure

```
topup-api/
├── cmd/api/                 # Application entry point
├── config/                  # Configuration management
├── internal/
│   ├── dto/                 # Data transfer objects
│   │   ├── request/         # Request DTOs
│   │   └── response/        # Response DTOs
│   ├── handlers/            # HTTP handlers
│   ├── middlewares/         # Gin middlewares
│   ├── models/              # Database models
│   ├── repository/          # Data access layer
│   ├── routes/              # Route definitions
│   └── services/            # Business logic
├── pkg/                     # Shared packages
│   ├── database/            # Database connection
│   ├── jwt/                 # JWT utilities
│   ├── payment/             # Payment gateway integration
│   └── utils/               # Utility functions
├── migrations/              # Database migrations
├── scripts/                 # Database scripts
├── docker-compose.yml       # Development environment
├── Dockerfile               # Production container
├── Dockerfile.dev           # Development container
└── Makefile                 # Build automation
```

## Available Make Commands

- `make docker-dev` - Start development environment
- `make docker-dev-down` - Stop development environment
- `make docker-logs` - View container logs
- `make run-hot` - Run locally with hot reload
- `make build` - Build production binary
- `make test` - Run tests
- `make clean` - Clean build artifacts

## Production Deployment

1. **Build the production image**
   ```bash
   docker build -f Dockerfile -t topup-api:latest .
   ```

2. **Deploy with Docker Compose**
   ```bash
   docker-compose -f docker-compose.prod.yml up -d
   ```

3. **Or use the provided production setup**
   ```bash
   make deploy-prod
   ```

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/services/...
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

Built with ❤️ using Go and Gin