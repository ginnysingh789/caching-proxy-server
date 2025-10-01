package mypackages

import (
	"github.com/redis/go-redis/v9"
)

var RedisCilent *redis.Client

func CreateRedisCilent() {
	// Create a Redis client
	RedisCilent = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Redis server address
		Password: "",               // No password by default
		DB:       0,                // Default DB
	})
}
