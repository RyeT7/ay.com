package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type FullTweet struct {
	Tweet        Tweet
	TweetMessage *TweetMessage
	TweetPoll    *TweetPoll
	Retweet      *Retweet
}

type Tweet struct {
	TweetID         uuid.UUID      `gorm:"primaryKey"`
	UserID          uuid.UUID      `gorm:"primaryKey"`
	TweetType       string         `gorm:"not null;default:message"`
	Category        pq.StringArray `gorm:"type:text[];default:array[]::text[]"`
	RepliedTo       *uuid.UUID     `gorm:"default:null"`
	IsAdvertisement bool           `gorm:"not null;default:false"`
	Community       *string        `gorm:"default:null"`
	LikesCount      int            `gorm:"not null;default:0"`
	RepliesCount    int            `gorm:"not null;default:0"`
	RetweetCount    int            `gorm:"not null;default:0"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt
}

type TweetMessage struct {
	TweetID uuid.UUID      `gorm:"primaryKey"`
	Content string         `gorm:"not null"`
	Media   pq.StringArray `gorm:"type:text[];default:array[]::text[]"`
}

type TweetPoll struct {
	TweetID      uuid.UUID `gorm:"primaryKey"`
	Content      string    `gorm:"not null"`
	Participants *string   `gorm:"default:null"`
	Option1      string    `gorm:"not null"`
	Option1Count int       `gorm:"not null"`
	Option2      string    `gorm:"not null"`
	Option2Count int       `gorm:"not null"`
	Option3      *string   `gorm:"default:null"`
	Option3Count *int      `gorm:"default:null"`
	Option4      *string   `gorm:"default:null"`
	Option4Count *int      `gorm:"default:null"`
}

type Retweet struct {
	TweetID       uuid.UUID `gorm:"primaryKey"`
	RepostedTweet uuid.UUID `gorm:"not null"`
}

type ScheduledTweetMessage struct {
	DraftID uuid.UUID `gorm:"primaryKey"`
	Content string    `gorm:"not null"`
	Image   *string   `gorm:"default:null"`
	Video   *string   `gorm:"default:null"`
}

type ScheduledTweetPoll struct {
	DraftID      uuid.UUID `gorm:"primaryKey"`
	Title        string    `gorm:"not null"`
	Participants *string   `gorm:"default:null"`
	Option1      string    `gorm:"not null"`
	Option2      string    `gorm:"not null"`
	Option3      *string   `gorm:"default:null"`
	Option4      *string   `gorm:"default:null"`
}

type ScheduledTweet struct {
	DraftID         uuid.UUID `gorm:"primaryKey"`
	Schedule        time.Time `gorm:"not null"`
	UserID          uuid.UUID `gorm:"primaryKey"`
	TweetType       string    `gorm:"not null;default:message"`
	IsReply         bool      `gorm:"not null;default:false"`
	IsAdvertisement bool      `gorm:"not null;default:false"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt
}

type TweetCategory struct {
	CategoryId   int    `gorm:"autoIncrement"`
	CategoryName string `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt
}

type RichText struct {
	HashtagId  int    `gorm:"autoIncrement"`
	Hashtag    string `gorm:"not null;unique"`
	TweetCount int    `gorm:"default:1"`
}

type TweetHashtags struct {
	TweetId   uuid.UUID `gorm:"primaryKey"`
	HashtagId int       `gorm:"primaryKey"`
}
