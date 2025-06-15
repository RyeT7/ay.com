package jwtutil

import (
	"time"

	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	"github.com/golang-jwt/jwt/v5"
)

var (
	AccessTokenSecret          = []byte(config.Getenverr("JWT_ACCESS_KEY"))
	RefreshTokenSecret         = []byte(config.Getenverr("JWT_REFRESH_KEY"))
	AccessTokenExpireDuration  = 30 * time.Minute
	RefreshTokenExpireDuration = 14 * 24 * time.Hour
)

type JWTClaims struct {
	UserID   string
	UserRole string
	jwt.RegisteredClaims
}
