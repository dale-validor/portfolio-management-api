package services

import (
    "gorm.io/gorm"
    "github.com/dale-validor/portfolio-management-api/internal/models"
 
)

type PortfolioService struct {
    db *gorm.DB
}

func NewPortfolioService(db *gorm.DB) *PortfolioService {
    return &PortfolioService{db: db}
}

func (s *PortfolioService) GetAllPortfolios() ([]models.Portfolio, error) {
    var portfolios []models.Portfolio
    err := s.db.Find(&portfolios).Error
    return portfolios, err
}

func (s *PortfolioService) GetPortfolioByID(id uint) (*models.Portfolio, error) {
    var portfolio models.Portfolio
    err := s.db.Preload("Holdings").First(&portfolio, id).Error
    return &portfolio, err
}

func (s *PortfolioService) CreatePortfolio(req *models.CreatePortfolioRequest) (*models.Portfolio, error) {
    portfolio := &models.Portfolio{
        Name:        req.Name,
        Description: req.Description,
        Currency:    req.Currency,
        CashBalance: req.CashBalance,
    }

    if portfolio.Currency == "" {
        portfolio.Currency = "USD"
    }

    err := s.db.Create(portfolio).Error
    return portfolio, err
}

func (s *PortfolioService) UpdatePortfolio(id uint, req *models.UpdatePortfolioRequest) (*models.Portfolio, error) {
    var portfolio models.Portfolio
    if err := s.db.First(&portfolio, id).Error; err != nil {
        return nil, err
    }

    if req.Name != "" {
        portfolio.Name = req.Name
    }
    if req.Description != "" {
        portfolio.Description = req.Description
    }
    if !req.CashBalance.IsZero() {
        portfolio.CashBalance = req.CashBalance
    }

    err := s.db.Save(&portfolio).Error
    return &portfolio, err
}

func (s *PortfolioService) DeletePortfolio(id uint) error {
    return s.db.Delete(&models.Portfolio{}, id).Error
}

func (s *PortfolioService) AddHolding(portfolioID uint, req *models.CreateHoldingRequest) (*models.Holding, error) {
    var portfolio models.Portfolio
    if err := s.db.First(&portfolio, portfolioID).Error; err != nil {
        return nil, err
    }

    holding := &models.Holding{
        PortfolioID:  portfolioID,
        Symbol:       req.Symbol,
        Quantity:     req.Quantity,
        AvgCost:      req.AvgCost,
        CurrentPrice: req.CurrentPrice,
    }

    holding.MarketValue = holding.Quantity.Mul(holding.CurrentPrice)
    costBasis := holding.Quantity.Mul(holding.AvgCost)
    holding.UnrealizedPL = holding.MarketValue.Sub(costBasis)

    err := s.db.Create(holding).Error
    return holding, err
}
