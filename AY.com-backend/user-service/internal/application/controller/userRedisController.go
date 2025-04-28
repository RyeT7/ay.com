package controller

import (
	"context"
	"fmt"

	"github.com/RyeT7/WEB-RU-242/internal/util"
	"github.com/redis/go-redis/v9"
)

type UserRedisController struct {
	Client *redis.Client
}

func NewUserRedisController() (*UserRedisController, error) {
	redisHost, err := util.Getenv("REDIS_HOST")
	if err != nil {
		return nil, err
	}

	redisPort, err := util.Getenv("REDIS_PORT")
	if err != nil {
		return nil, err
	}

	redisAddr := fmt.Sprintf("%s:%s", redisHost, redisPort)

	controller := UserRedisController{
		Client: redis.NewClient(&redis.Options{
			Addr:     redisAddr,
			Password: "",
			DB:       0,
		}),
	}

	_, err = controller.Client.Ping(context.Background()).Result()
	if err != nil {
		return nil, err
	}

	return &controller, nil
}
