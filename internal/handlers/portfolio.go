package handlers

import (
    "net/http"
    "strconv"
    
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "github.com/dale-validor/portfolio-management-api/internal/models"
    "github.com/dale-validor/portfolio-management-api/internal/services"
)

type PortfolioHandler struct {
    portfolioService *services.PortfolioService
}

func NewPortfolioHandler(db *gorm.DB) *PortfolioHandler {
    return &PortfolioHandler{
        portfolioService: services.NewPortfolioService(db),
    }
}

func (h *PortfolioHandler) GetPortfolios(c *gin.Context) {
    portfolios, err := h.portfolioService.GetAllPortfolios()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve portfolios"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data":  portfolios,
        "count": len(portfolios),
    })
}

func (h *PortfolioHandler) CreatePortfolio(c *gin.Context) {
    var req models.CreatePortfolioRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    portfolio, err := h.portfolioService.CreatePortfolio(&req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create portfolio"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"data": portfolio})
}

func (h *PortfolioHandler) GetPortfolio(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid portfolio ID"})
        return
    }

    portfolio, err := h.portfolioService.GetPortfolioByID(uint(id))
    if err != nil {
        if err == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": "Portfolio not found"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve portfolio"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"data": portfolio})
}

func (h *PortfolioHandler) AddHolding(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid portfolio ID"})
        return
    }

    var req models.CreateHoldingRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    holding, err := h.portfolioService.AddHolding(uint(id), &req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add holding"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"data": holding})
}
