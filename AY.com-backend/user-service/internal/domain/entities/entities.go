package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	UserID         uuid.UUID `gorm:"primaryKey"`
	GoogleID       string
	Name           string `gorm:"not null"`
	Username       string `gorm:"not null;unique"`
	Email          string `gorm:"not null;unique"`
	Password       string
	Gender         string
	ProfilePicture string `gorm:"default:'https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg'"`
	Banner         string `gorm:"default:'https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultbanner.jpg'"`
	Dob            time.Time
	Bio            string    `gorm:"default:''"`
	Role           string    `gorm:"default:user;check:role IN ('user', 'admin')"`
	FollowersCount int       `gorm:"not null;default:0"`
	FollowingCount int       `gorm:"not null;default:0"`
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
	QuestionContent string `gorm:"not null;unique"`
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

type PremiumRequest struct {
	RequestId              uuid.UUID `gorm:"primaryKey"`
	UserID                 uuid.UUID `gorm:"not null"`
	EncryptedNICN          string    `gorm:"not null"`
	Reason                 string    `gorm:"not null"`
	FaceVerificationPicURL string    `gorm:"not null"`
	Status                 string    `gorm:"default:pending;check:status IN ('pending', 'approved', 'rejected')"`
	CreatedAt              time.Time
	UpdatedAt              time.Time
}
