package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client
var ctx = context.Background()

func initRedis() {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatal("redis URL parse failed:", err)
	}
	rdb = redis.NewClient(opts)

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal("redis connection failed:", err)
	}

	log.Println("connected to redis")
}

func cacheURL(code, originalURL string) {
	rdb.Set(ctx, "url:"+code, originalURL, 24*time.Hour)
}

func getCachedURL(code string) (string, bool) {
	val, err := rdb.Get(ctx, "url:"+code).Result()
	if err != nil {
		return "", false
	}
	return val, true
}

func deleteCachedURL(code string) {
	rdb.Del(ctx, "url:"+code)
}
