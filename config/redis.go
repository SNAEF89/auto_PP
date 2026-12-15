package config

import (
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient() *redis.Client {
	address := os.Getenv("REDIS_ADDRESS")

	if address == "" {
		address = "127.0.0.1:6379"
	}

	return redis.NewClient(&redis.Options{
		Addr:                  address,
		DB:                    0,
		DialTimeout:           500 * time.Millisecond,
		ReadTimeout:           500 * time.Millisecond,
		WriteTimeout:          500 * time.Millisecond,
		MaxRetries:            -1,
		ContextTimeoutEnabled: true,
	})
}
