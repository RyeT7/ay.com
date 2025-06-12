package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Community struct {
	CommunityId uuid.UUID      `gorm:"primaryKey"`
	Name        string         `gorm:"not null"`
	Description string         `gorm:"not null"`
	Icon        string         `gorm:"not null"`
	Banner      string         `gorm:"not null"`
	Categories  pq.StringArray `gorm:"type:text[];default:array[]::text[]"`
	Rules       pq.StringArray `gorm:"type:text[];default:array[]::text[]"`
	MemberCount int64          `gorm:"not null;default:0"`
	Status      string         `gorm:"default:pending;check:status IN ('pending', 'rejected', 'accepted')"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt
}

type CommunityDetail struct {
	CommunityId uuid.UUID `gorm:"primaryKey"`
	MemberId    uuid.UUID `gorm:"primaryKey"`
	Role        string    `gorm:"default:pending;check:role IN ('pending', 'rejected',  'member', 'moderator', 'owner')"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt
}

type CommunityCategory struct {
	CategoryId   int    `gorm:"autoIncrement"`
	CategoryName string `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt
}
