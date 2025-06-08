package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Chatroom struct {
	ChatroomID      uuid.UUID `gorm:"primaryKey"`
	ChatroomName    string    `gorm:"default:''"`
	ChatroomPicture string    `gorm:"default:''"`
	Type            string    `gorm:"default:''"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt
}

type ChatroomDetail struct {
	ChatroomID   uuid.UUID `gorm:"primaryKey"`
	UserID       uuid.UUID `gorm:"primaryKey"`
	CreatedAt    time.Time
	DeletedAt    gorm.DeletedAt
	DeletedForMe bool `gorm:"default:false"`
}

type Message struct {
	MessageID  uuid.UUID `gorm:"primaryKey"`
	ChatroomID uuid.UUID `gorm:"not null"`
	SenderID   uuid.UUID `gorm:"not null"`
	Message    string
	Media      string `gorm:"default:''"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt
}
