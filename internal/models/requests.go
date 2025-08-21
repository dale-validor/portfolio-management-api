package models

import "github.com/shopspring/decimal"

type CreatePortfolioRequest struct {
    Name        string          `json:"name" binding:"required,min=1,max=100"`
    Description string          `json:"description" binding:"max=500"`
    Currency    string          `json:"currency" binding:"omitempty,len=3"`
    CashBalance decimal.Decimal `json:"cash_balance"`
}

type UpdatePortfolioRequest struct {
    Name        string          `json:"name" binding:"omitempty,min=1,max=100"`
    Description string          `json:"description" binding:"omitempty,max=500"`
    CashBalance decimal.Decimal `json:"cash_balance"`
}

type CreateHoldingRequest struct {
    Symbol       string          `json:"symbol" binding:"required,min=1,max=10"`
    Quantity     decimal.Decimal `json:"quantity" binding:"required"`
    AvgCost      decimal.Decimal `json:"avg_cost" binding:"required"`
    CurrentPrice decimal.Decimal `json:"current_price" binding:"required"`
}

type UpdateHoldingRequest struct {
    Quantity     decimal.Decimal `json:"quantity"`
    CurrentPrice decimal.Decimal `json:"current_price"`
}
