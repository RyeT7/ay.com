package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"github.com/redis/go-redis/v9"
)

type AuthRepository struct {
	redis *redis.Client
}

func NewAuthRespository(redis *redis.Client) *AuthRepository {
	return &AuthRepository{
		redis: redis,
	}
}

func (r *AuthRepository) CreateOTP(ctx context.Context, otp string, email string) error {
	key := fmt.Sprintf("otp$%s", email)

	otpr, err := r.redis.Get(ctx, key).Result()

	if err == nil {
		var temp entities.OTP
		err = json.Unmarshal([]byte(otpr), &temp)
		if err != nil {
			return err
		} else {
			_, err := r.redis.Del(ctx, key).Result()
			if err != nil {
				return err
			}
		}
	}

	otpj, err := json.Marshal(
		entities.OTP{
			Email: email,
			OTP:   otp,
		},
	)
	if err != nil {
		return err
	}

	_, err = r.redis.Set(
		ctx,
		key,
		otpj,
		entities.OTPExpiryTime,
	).Result()
	if err != nil {
		return err
	}

	return nil
}

func (r *AuthRepository) GetOTP(ctx context.Context, email string) (*entities.OTP, error) {
	key := fmt.Sprintf("otp$%s", email)

	otp, err := r.redis.Get(ctx, key).Result()

	if err == nil {
		var otps entities.OTP
		err = json.Unmarshal([]byte(otp), &otps)
		if err == nil {
			return &otps, nil
		}
	}

	return nil, err
}
