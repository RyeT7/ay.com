package entities

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type RegisterUserRequest struct {
	Name                      string  `json:"name" binding:"required"`
	Username                  string  `json:"username" binding:"required"`
	Email                     string  `json:"email" binding:"required"`
	Password                  string  `json:"password" binding:"required"`
	Gender                    string  `json:"gender" binding:"required"`
	ProfilePicture            []byte  `json:"profile_picture"`
	ProfilePictureContentType *string `json:"profile_picture_content_type"`
	Banner                    []byte  `json:"banner"`
	BannerContentType         *string `json:"banner_content_type"`
	Dob                       string  `json:"dob" binding:"required"`
	SecurityQuestion          string  `json:"security_question" binding:"required"`
	SecurityAnswer            string  `json:"security_answer" binding:"required"`
	Otp                       string  `json:"otp" binding:"required"`
}

type RegisterUserResponse struct {
	Status bool `json:"status" binding:"required"`
}

type LoginUserRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginUserResponse struct {
	Status       bool   `json:"status" binding:"required"`
	AccessToken  string `json:"access_token" binding:"required"`
	RefreshToken string `json:"refresh_token" binding:"required"`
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
	Status       bool    `json:"status" binding:"required"`
	Login        bool    `json:"login" binding:"required"`
	AccessToken  *string `json:"access_token" binding:"required"`
	RefreshToken *string `json:"refresh_token" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RefreshResponse struct {
	Status       bool   `json:"status" binding:"required"`
	AccessToken  string `json:"access_token" binding:"required"`
	RefreshToken string `json:"refresh_token" binding:"required"`
}
