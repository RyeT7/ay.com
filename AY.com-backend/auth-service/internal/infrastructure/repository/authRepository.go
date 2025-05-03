package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/jwtutil"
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

func (r *AuthRepository) SaveRefreshToken(ctx context.Context, userId string, token string) error {
	key := fmt.Sprintf("refreshToken$%s", userId)

	rt, err := r.redis.Get(ctx, key).Result()
	if err == nil {
		var temp string
		err = json.Unmarshal([]byte(rt), &temp)
		if err != nil {
			return err
		} else {
			_, err = r.redis.Del(ctx, key).Result()
			if err != nil {
				return err
			}
		}
	}

	_, err = r.redis.Set(ctx, key, token, jwtutil.RefreshTokenExpireDuration).Result()
	if err != nil {
		return err
	}

	return nil
}

func (r *AuthRepository) GetRefreshToken(ctx context.Context, userId string) (*string, error) {
	key := fmt.Sprintf("refreshToken$%s", userId)

	rt, err := r.redis.Get(ctx, key).Result()
	if err == nil {
		var temp string
		err = json.Unmarshal([]byte(rt), &temp)
		if err == nil {
			return &temp, nil
		}
	}

	return nil, err
}

func (r *AuthRepository) DeleteRefreshToken(ctx context.Context, userId string) error {
	key := fmt.Sprintf("refreshToken$%s", userId)

	_, err := r.redis.Del(ctx, key).Result()
	if err != nil {
		return err
	}

	return nil
}
