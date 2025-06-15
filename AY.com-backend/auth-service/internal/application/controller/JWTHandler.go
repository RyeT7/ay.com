package controller

import (
	"time"

	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/jwtutil"
	"github.com/golang-jwt/jwt/v5"
)

func CreateAccessToken(userID string, userRole string) (string, error) {
	claims := &jwtutil.JWTClaims{
		UserID:   userID,
		UserRole: userRole,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(jwtutil.AccessTokenExpireDuration)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtutil.AccessTokenSecret)
}

func CreateRefreshToken(userID string, userRole string) (string, error) {
	claims := &jwtutil.JWTClaims{
		UserID:   userID,
		UserRole: userRole,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(jwtutil.RefreshTokenExpireDuration)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtutil.RefreshTokenSecret)
}
