package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Like struct {
	LikeID    uuid.UUID `gorm:"primaryKey"`
	TweetID   uuid.UUID `gorm:"not null"`
	LikedBy   uuid.UUID `gorm:"not null"`
	CreatedAt time.Time 
	UpdatedAt time.Time `gorm:"not null"`
	DeletedAt gorm.DeletedAt
}

type Bookmark struct {
	BookmarkID   uuid.UUID `gorm:"primaryKey"`
	TweetID      uuid.UUID `gorm:"not null"`
	BookmarkedBy uuid.UUID `gorm:"not null"`
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
	DeletedAt    gorm.DeletedAt
}
