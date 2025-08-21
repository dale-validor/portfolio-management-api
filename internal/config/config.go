package config

import (
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    Environment string
    ServerPort  string
    DatabaseURL string
    JWTSecret   string
}

func Load() *Config {
    // Load .env file if it exists (development)
    godotenv.Load()

    return &Config{
        Environment: getEnv("ENVIRONMENT", "development"),
        ServerPort:  getEnv("SERVER_PORT", "8081"),
        DatabaseURL: getEnv("DATABASE_URL", "postgres://portfolio_user:portfolio_pass@localhost:5432/portfolio_db?sslmode=disable"),
        JWTSecret:   getEnv("JWT_SECRET", "your-secret-key"),
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
