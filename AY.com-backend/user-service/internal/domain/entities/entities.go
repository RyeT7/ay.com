package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	UserID         uuid.UUID `gorm:"primaryKey"`
	Name           string    `gorm:"not null;unique"`
	Username       string    `gorm:"not null"`
	Email          string    `gorm:"not null;unique"`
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

type UserHandle struct {
	UserID     uuid.UUID
	QuestionID int
	Answer     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type SecurityQuestions struct {
	QuestionID      int    `gorm:"autoIncrement"`
	QuestionContent string `gorm:"not null"`
}
