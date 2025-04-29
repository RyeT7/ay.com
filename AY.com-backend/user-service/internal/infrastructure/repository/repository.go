package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type UserRepository struct {
	database *gorm.DB
	redis    *redis.Client
}

func NewUserRepository(db *gorm.DB, redis *redis.Client) *UserRepository {
	return &UserRepository{
		database: db,
		redis:    redis,
	}
}

func (r *UserRepository) GetUserById(userId uuid.UUID) (*entities.User, error) {
	ctx := context.Background()
	key := fmt.Sprintf("user:%s", userId.String())

	redUser, err := r.redis.Get(ctx, key).Result()

	if err == nil {
		var user entities.User
		err = json.Unmarshal([]byte(redUser), &user)
		if err == nil {
			log.Print("User retrieved from redis cache")
			return &user, nil
		}
	}

	user := entities.User{
		UserID: userId,
	}

	result := r.database.First(&user)
	if result.Error != nil {
		return nil, result.Error
	}

	data, err := json.Marshal(user)
	if err != nil {
		return nil, err
	}

	redisErr := r.redis.Set(ctx, key, data, time.Hour)
	if redisErr.Err() != nil {
		log.Output(3, redisErr.Err().Error())
	}

	return &user, nil
}

func (r *UserRepository) CreateUser(user entities.User) error {
	result := r.database.Create(&user)

	if result.Error != nil {
		return result.Error
	}

	ctx := context.Background()
	key := fmt.Sprintf("user:%s", user.UserID.String())

	data, err := json.Marshal(user)
	if err != nil {
		return err
	}

	return r.redis.Set(ctx, key, data, time.Hour).Err()
}

func (r *UserRepository) GetUserByEmail(email string) (*entities.User, error) {
	ctx := context.Background()
	key := fmt.Sprintf("user:%s", email)

	redUser, err := r.redis.Get(ctx, key).Result()

	if err == nil {
		var user entities.User
		err = json.Unmarshal([]byte(redUser), &user)
		if err == nil {
			log.Print("User retrieved from redis cache")
			return &user, nil
		}
	}

	var user entities.User

	result := r.database.First(&user).Where("email = ?", email)
	if result.Error != nil {
		return nil, result.Error
	}

	data, err := json.Marshal(user)
	if err != nil {
		return nil, err
	}

	redisErr := r.redis.Set(ctx, key, data, time.Hour)
	if redisErr.Err() != nil {
		log.Output(3, redisErr.Err().Error())
	}

	return &user, nil
}
