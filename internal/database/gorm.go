package database

import (
	"fmt"
	"log"

	"soal-test-tahap-2-rest-api-golang/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("gorm open: %w", err)
	}
	if err := db.AutoMigrate(
		&models.User{},
		&models.TopUp{},
		&models.Payment{},
		&models.Transfer{},
		&models.Transaction{},
	); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}
	log.Println("database migrated (gorm auto-migrate)")
	return db, nil
}
