package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"nahuy.life/forums/models"
)

var database *gorm.DB

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file", err)
	}

	dsn := os.Getenv("DSN")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed connecting to database", err)
	}
	database = db
}

func main() {
	database.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.Thread{},
		&models.Category{},
	)
}
