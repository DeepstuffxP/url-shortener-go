package main

import "time"

type User struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"unique;not null"`
	Password  string    `json:"password" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
}

type ShortURL struct {
	ID          int       `json:"id" gorm:"primaryKey"`
	Code        string    `json:"code" gorm:"unique;not null"`
	OriginalURL string    `json:"original_url" gorm:"not null"`
	UserID      int       `json:"user_id"`
	Clicks      int       `json:"clicks" gorm:"default:0"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateURLRequest struct {
	URL        string `json:"url" binding:"required"`
	ExpiryDays int    `json:"expiry_days"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
