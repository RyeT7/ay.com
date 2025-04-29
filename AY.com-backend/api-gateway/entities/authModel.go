package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RegisterUserRequest struct {
	Name           string     `json:"name"`
	Username       string     `json:"username"`
	Email          string     `json:"email"`
	Password       string     `json:"password"`
	Gender         string     `json:"gender"`
	ProfilePicture *string    `json:"profile_picture"`
	Banner         *string    `json:"banner"`
	Dob            *time.Time `json:"dob"`
}

type RegisterUserResponse struct {
	Status bool `json:"status"`
}

type LoginUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginUserResponse struct {
	Status bool     `json:"status"`
	User   AuthUser `json:"user"`
}

type AuthUser struct {
	UserID         uuid.UUID      `json:"userid"`
	Name           string         `json:"name"`
	Username       string         `json:"username"`
	Email          string         `json:"email"`
	Password       string         `json:"password"`
	Gender         string         `json:"gender"`
	ProfilePicture string         `json:"profile_picture"`
	Banner         string         `json:"banner"`
	Dob            time.Time      `json:"dob"`
	LastLoginAt    time.Time      `json:"last_login_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at"`
}
