package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func registerHandler(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	if err := createUser(req.Username, string(hashed)); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"status": "registered successfully"})
}

func loginHandler(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := getUserByUsername(req.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	token, err := generateToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func shortenHandler(c *gin.Context) {
	var req CreateURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt("userID")

	// generate short code
	code := uuid.New().String()[:8]

	expiryDays := req.ExpiryDays
	if expiryDays <= 0 {
		expiryDays = 7
	}

	if err := saveURL(code, req.URL, userID, expiryDays); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save url"})
		return
	}

	// cache it
	cacheURL(code, req.URL)

	c.JSON(http.StatusCreated, gin.H{
		"short_url":  "http://localhost:8080/" + code,
		"code":       code,
		"expires_in": expiryDays,
	})
}

func redirectHandler(c *gin.Context) {
	code := c.Param("code")

	// check cache first
	if originalURL, found := getCachedURL(code); found {

		go incrementClicks(code)
		c.Redirect(http.StatusMovedPermanently, originalURL)
		return
	}

	// cache miss
	shortURL, err := getURL(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "url not found"})
		return
	}

	if time.Now().After(shortURL.ExpiresAt) {
		deleteCachedURL(code)
		c.JSON(http.StatusGone, gin.H{"error": "url has expired"})
		return
	}

	// cache for next time
	cacheURL(code, shortURL.OriginalURL)

	go incrementClicks(code)

	c.Redirect(http.StatusMovedPermanently, shortURL.OriginalURL)
}

func statsHandler(c *gin.Context) {
	code := c.Param("code")

	shortURL, err := getStats(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "url not found"})
		return
	}

	c.JSON(http.StatusOK, shortURL)
}
