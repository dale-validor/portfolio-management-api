package main

import (
    "log"
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/dale-validor/portfolio-management-api/internal/config"
    "github.com/dale-validor/portfolio-management-api/internal/database"
    "github.com/dale-validor/portfolio-management-api/internal/handlers"
    "github.com/dale-validor/portfolio-management-api/internal/middleware"
)

func main() {
    cfg := config.Load()

    // Connect to database
    db, err := database.Connect(cfg.DatabaseURL)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }

    // Setup Gin
    if cfg.Environment == "production" {
        gin.SetMode(gin.ReleaseMode)
    }

    r := gin.New()
    r.Use(gin.Logger())
    r.Use(gin.Recovery())
    r.Use(middleware.CORS())

    // Health check endpoint
    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "status":  "healthy",
            "service": "portfolio-service",
        })
    })

    // Initialize handlers
    portfolioHandler := handlers.NewPortfolioHandler(db)

    // API routes
    api := r.Group("/api/v1")
    {
        portfolios := api.Group("/portfolios")
        {
            portfolios.GET("", portfolioHandler.GetPortfolios)
            portfolios.POST("", portfolioHandler.CreatePortfolio)
            portfolios.GET("/:id", portfolioHandler.GetPortfolio)
            portfolios.POST("/:id/holdings", portfolioHandler.AddHolding)
        }
    }

    log.Printf("Portfolio service starting on port %s", cfg.ServerPort)
    log.Fatal(r.Run(":" + cfg.ServerPort))
}
