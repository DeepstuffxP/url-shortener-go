package main

import (
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func initDB() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=5432 dbname=urlshortener port=5432 sslmode=disable"
	}

	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("DB connection failed!:", err)
	}

	//migrate
	db.AutoMigrate(&User{}, &ShortURL{})

	log.Println("connected to postgres")
}

func createUser(username, hashedPassword string) error {
	result := db.Create(&User{Username: username, Password: hashedPassword})
	return result.Error
}

func saveURL(code, originalURL string, userID, expiryDays int) error {
	expiresAt := time.Now().AddDate(0, 0, expiryDays)
	result := db.Create(&ShortURL{
		Code:        code,
		OriginalURL: originalURL,
		UserID:      userID,
		ExpiresAt:   expiresAt,
	})
	return result.Error
}

func getURL(code string) (*ShortURL, error) {
	var u ShortURL
	result := db.Where("code = ?", code).First(&u)
	return &u, result.Error
}

func incrementClicks(code string) {
	db.Model(&ShortURL{}).Where("code=?", code).UpdateColumn("clicks", gorm.Expr("clicks + 1"))
}

func getStats(code string) (*ShortURL, error) {
	var u ShortURL
	result := db.Where("code=?", code).First(&u)
	return &u, result.Error
}

func getUserByUsername(username string) (*User, error) {
	var u User
	result := db.Where("username= ?", username).First(&u)
	return &u, result.Error
}
