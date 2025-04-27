package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	UserID         uuid.UUID `gorm:"primaryKey"`
	Name           string    `gorm:"not null"`
	Username       string    `gorm:"not null"`
	Email          string    `gorm:"not null"`
	Password       string    `gorm:"not null"`
	Gender         string
	ProfilePicture string
	Banner         string
	Dob            time.Time
	LastLoginAt    time.Time `gorm:"default:current_timestamp"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt
}
