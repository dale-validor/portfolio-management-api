
```markdown
# Portfolio Management API

A microservices-based trading portfolio management system built with Go and Kubernetes.

## 🚀 Features

- **Portfolio Management**: Create and manage investment portfolios
- **Holdings Tracking**: Track stock positions with cost basis and P&L
- **RESTful API**: Clean, documented API endpoints
- **Docker Ready**: Containerized for easy deployment
- **Database Integration**: PostgreSQL with GORM

## 🛠️ Tech Stack

- **Backend**: Go 1.25 with Gin framework
- **Database**: PostgreSQL with GORM
- **Containerization**: Docker & Docker Compose
- **Financial Data**: Decimal precision for monetary calculations

## 🚀 Quick Start

### Prerequisites
- Go 1.25+
- Docker & Docker Compose

### Setup
```bash
# Clone the repository
git clone https://github.com/dale-validor/portfolio-management-api.git
cd portfolio-management-api

# Setup environment
make setup

# Start infrastructure (PostgreSQL)
make infra-up

# Run the service
go run cmd/portfolio-service/main.go
```

### Test the API
```bash
# Health check
curl http://localhost:8081/health

# Create a portfolio
curl -X POST http://localhost:8081/api/v1/portfolios \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Portfolio",
    "description": "Investment portfolio",
    "cash_balance": 10000.00
  }'

# Add a stock holding
curl -X POST http://localhost:8081/api/v1/portfolios/1/holdings \
  -H "Content-Type: application/json" \
  -d '{
    "symbol": "AAPL",
    "quantity": 10,
    "avg_cost": 150.00,
    "current_price": 175.25
  }'
```

## 📖 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/health` | Health check |
| `GET` | `/api/v1/portfolios` | List all portfolios |
| `POST` | `/api/v1/portfolios` | Create new portfolio |
| `GET` | `/api/v1/portfolios/{id}` | Get portfolio by ID |
| `POST` | `/api/v1/portfolios/{id}/holdings` | Add holding to portfolio |

## 🏗️ Architecture

- **Clean Architecture**: Separation of concerns with handlers, services, and models
- **Database Layer**: GORM for database operations
- **HTTP Layer**: Gin framework for REST APIs
- **Validation**: Request validation with proper error handling
- **Middleware**: CORS support for frontend integration

## 🔮 Roadmap

- [ ] Market data integration
- [ ] Trade execution simulation
- [ ] Risk analytics and portfolio metrics
- [ ] WebSocket real-time updates
- [ ] Kubernetes deployment
- [ ] CI/CD pipeline

## 📄 License

This project is licensed under the MIT License
