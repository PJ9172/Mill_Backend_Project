package database

import (
	"log"
	"os"

	"annapurna-backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Default local connection
		// dsn = "host=localhost user=postgres password=5000 dbname=annapurna port=5432 sslmode=disable TimeZone=Asia/Kolkata"
		dsn = "host=localhost user=postgres password=5000 dbname=annapurna port=5432"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Failed to connect to database. \n", err)
	}

	log.Println("Connected to database successfully")

	db.AutoMigrate(&models.User{}, &models.Grain{}, &models.Transaction{}, &models.Settings{})
	DB = db
}
