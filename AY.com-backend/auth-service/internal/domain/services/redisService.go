package services

import (
	"context"
	"fmt"
	"log"

	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	"github.com/redis/go-redis/v9"
)

type RedisService struct {
	Client *redis.Client
}

func NewRedisService() (*RedisService, error) {
	redisPort, err := config.Getenv("REDIS_PORT")
	if err != nil {
		log.Fatal(err)
	}

	redisHost, err := config.Getenv("REDIS_HOST")
	if err != nil {
		log.Fatal(err)
	}

	redisAddr := fmt.Sprintf("%s:%s", redisHost, redisPort)

	redis := RedisService{
		Client: redis.NewClient(&redis.Options{
			Addr:     redisAddr,
			Password: "",
			DB:       0,
		}),
	}

	_, err = redis.Client.Ping(context.Background()).Result()
	if err != nil {
		return &RedisService{}, err
	}

	return &redis, nil
}
