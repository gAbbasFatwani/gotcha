package config

import (
	"context"
	"os"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func InitRedis() {
	addr := os.Getenv("REDIS_ADDR")
	RedisClient = redis.NewClient(&redis.Options{
		Addr: addr,
	})
	// ping in main to verify
	_ = RedisClient
}

func GetRedis() *redis.Client {
	return RedisClient
}

func Ctx() context.Context {
	return context.Background()
}
