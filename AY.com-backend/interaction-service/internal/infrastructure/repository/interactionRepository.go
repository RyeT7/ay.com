package repository

import (
	"context"

	"github.com/RyeT7/WEB-RU-242/interaction-service/internal/domain/entities"
	"gorm.io/gorm"
)

type InteractionRepository struct {
	db *gorm.DB
}

func NewInteractionRepository(db *gorm.DB) *InteractionRepository {
	return &InteractionRepository{db: db}
}

func (r *InteractionRepository) GetUserLikes(ctx context.Context, userID string) ([]string, error) {
	var likes []string
	if err := r.db.Model(&entities.Like{}).Where("liked_by = ?", userID).Pluck("tweet_id", &likes).Error; err != nil {
		return nil, err
	}
	return likes, nil
}

func (r *InteractionRepository) GetUserBookmarks(ctx context.Context, userID string) ([]string, error) {
	var bookmarks []string
	if err := r.db.Model(&entities.Bookmark{}).Where("bookmarked_by = ?", userID).Pluck("tweet_id", &bookmarks).Error; err != nil {
		return nil, err
	}
	return bookmarks, nil
}

func (r *InteractionRepository) LikeTweet(ctx context.Context, like *entities.Like) error {
	return r.db.Create(like).Error
}

func (r *InteractionRepository) BookmarkTweet(ctx context.Context, bookmark *entities.Bookmark) error {
	return r.db.Create(bookmark).Error
}
