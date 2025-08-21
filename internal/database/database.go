package database

import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "github.com/dale-validor/portfolio-management-api/internal/models"
)

func Connect(dsn string) (*gorm.DB, error) {
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        return nil, err
    }
    
    // Auto migrate schemas
    err = db.AutoMigrate(
        &models.Portfolio{},
        &models.Holding{},
    )
    if err != nil {
        return nil, err
    }
    
    return db, nil
}
