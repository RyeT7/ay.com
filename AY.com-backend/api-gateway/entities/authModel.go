package entities

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type RegisterUserRequest struct {
	Name           string     `json:"name" binding:"required"`
	Username       string     `json:"username" binding:"required"`
	Email          string     `json:"email" binding:"required"`
	Password       string     `json:"password" binding:"required"`
	Gender         string     `json:"gender" binding:"required"`
	ProfilePicture *string    `json:"profile_picture"`
	Banner         *string    `json:"banner"`
	Dob            *time.Time `json:"dob" binding:"required"`
	Otp            string     `json:"otp" binding:"required"`
}

type RegisterUserResponse struct {
	Status bool `json:"status" binding:"required"`
}

type LoginUserRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginUserResponse struct {
	Status bool     `json:"status" binding:"required"`
	User   AuthUser `json:"user" binding:"required"`
}

type AuthUser struct {
	UserID         uuid.UUID      `json:"userid" binding:"required"`
	Name           string         `json:"name" binding:"required"`
	Username       string         `json:"username" binding:"required"`
	Email          string         `json:"email" binding:"required"`
	Password       string         `json:"password" binding:"required"`
	Gender         string         `json:"gender" binding:"required"`
	ProfilePicture string         `json:"profile_picture" binding:"required"`
	Banner         string         `json:"banner" binding:"required"`
	Dob            time.Time      `json:"dob" binding:"required"`
	LastLoginAt    time.Time      `json:"last_login_at" binding:"required"`
	CreatedAt      time.Time      `json:"created_at" binding:"required"`
	UpdatedAt      time.Time      `json:"updated_at" binding:"required"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at" binding:"required"`
}

type SendOTPRequest struct {
	Email string `json:"email" binding:"required"`
}

type SendOTPResponse struct {
	Status bool                  `json:"status" binding:"required"`
	Time   timestamppb.Timestamp `json:"time" binding:"required"`
}

type GoogleSignInRequest struct {
	Code string `json:"code" binding:"required"`
}

type GoogleSignInResponse struct {
	Status bool `json:"status" binding:"required"`
}
