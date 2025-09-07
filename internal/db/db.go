package db

import (
	"log"

	"github.com/CreativeLab/currencyUpdater/internal/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(dsn string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	return db
}

func RunMigrations(db *gorm.DB) {
	if err := db.AutoMigrate(&entity.Currency{}); err != nil {
		log.Fatalf("migration failed: %v", err)
	}
	log.Println("Migration completed!")
}
