package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
			c.Abort()
			return
		}

		claims, err := validateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

func main() {
	initDB()
	initRedis()

	r := gin.Default()

	// public routes
	r.POST("/register", registerHandler)
	r.POST("/login", loginHandler)
	r.GET("/:code", redirectHandler)

	// protected routes
	auth := r.Group("/")
	auth.Use(authMiddleware())
	{
		auth.POST("/shorten", shortenHandler)
		auth.GET("/stats/:code", statsHandler)
	}

	r.Run(":8080")
}
