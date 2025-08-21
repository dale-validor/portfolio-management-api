package models

import (
    "time"
    "github.com/shopspring/decimal"
)

type Portfolio struct {
    ID          uint            `json:"id" gorm:"primaryKey"`
    Name        string          `json:"name" gorm:"not null"`
    Description string          `json:"description"`
    Currency    string          `json:"currency" gorm:"default:'USD'"`
    CashBalance decimal.Decimal `json:"cash_balance" gorm:"type:decimal(15,2);default:0"`
    CreatedAt   time.Time       `json:"created_at"`
    UpdatedAt   time.Time       `json:"updated_at"`
    Holdings    []Holding       `json:"holdings,omitempty"`
}

type Holding struct {
    ID          uint            `json:"id" gorm:"primaryKey"`
    PortfolioID uint            `json:"portfolio_id" gorm:"not null"`
    Symbol      string          `json:"symbol" gorm:"not null"`
    Quantity    decimal.Decimal `json:"quantity" gorm:"type:decimal(15,4)"`
    AvgCost     decimal.Decimal `json:"avg_cost" gorm:"type:decimal(15,4)"`
    CurrentPrice decimal.Decimal `json:"current_price" gorm:"type:decimal(15,4)"`
    MarketValue decimal.Decimal `json:"market_value" gorm:"type:decimal(15,2)"`
    UnrealizedPL decimal.Decimal `json:"unrealized_pl" gorm:"type:decimal(15,2)"`
    UpdatedAt   time.Time       `json:"updated_at"`
}
