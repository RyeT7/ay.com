package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	UserID         uuid.UUID `gorm:"primaryKey"`
	GoogleID       string    `gorm:"unique"`
	Name           string    `gorm:"not null;unique"`
	Username       string    `gorm:"not null"`
	Email          string    `gorm:"not null;unique"`
	Password       string
	Gender         string
	ProfilePicture string
	Banner         string
	Dob            time.Time
	LastLoginAt    time.Time `gorm:"default:current_timestamp"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt
}

type UserSecurity struct {
	UserID     uuid.UUID `gorm:"primaryKey"`
	QuestionID int       `gorm:"primaryKey"`
	Answer     string    `gorm:"not null"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type SecurityQuestions struct {
	QuestionID      int    `gorm:"autoIncrement"`
	QuestionContent string `gorm:"not null"`
}

type VerifiedUser struct {
	UserID    uuid.UUID `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"primaryKey"`
	DeletedAt gorm.DeletedAt
}

type BannedUser struct {
	UserID    uuid.UUID `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"primaryKey"`
	DeletedAt gorm.DeletedAt
}

type UserSettings struct {
	UserID     uuid.UUID `gorm:"primaryKey"`
	Theme      string    `gorm:"default:light"`
	Newsletter bool      `gorm:"default:false"`
	Private    bool      `gorm:"default:false"`
}
