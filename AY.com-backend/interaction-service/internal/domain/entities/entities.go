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
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
}

type Bookmark struct {
	BookmarkID   uuid.UUID `gorm:"primaryKey"`
	TweetID      uuid.UUID `gorm:"not null"`
	BookmarkedBy uuid.UUID `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt
}

type Follow struct {
	FollowID    uuid.UUID `gorm:"primaryKey"`
	UserID      uuid.UUID `gorm:"not null"`
	FollowingID uuid.UUID `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt
}
