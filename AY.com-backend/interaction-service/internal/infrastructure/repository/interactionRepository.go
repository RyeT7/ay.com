package repository

import (
	"context"

	"github.com/RyeT7/WEB-RU-242/interaction-service/internal/domain/entities"
	"github.com/google/uuid"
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

func (r *InteractionRepository) UnlikeTweet(ctx context.Context, likedBy uuid.UUID, tweetID uuid.UUID) error {
	like := &entities.Like{
		LikedBy: likedBy,
		TweetID: tweetID,
	}

	return r.db.Where("liked_by = ? AND tweet_id = ?", like.LikedBy, like.TweetID).Delete(like).Error
}

func (r *InteractionRepository) UnbookmarkTweet(ctx context.Context, bookmarkedBy uuid.UUID, tweetID uuid.UUID) error {
	bookmark := &entities.Bookmark{
		BookmarkedBy: bookmarkedBy,
		TweetID:      tweetID,
	}

	return r.db.Where("bookmarked_by = ? AND tweet_id = ?", bookmark.BookmarkedBy, bookmark.TweetID).Delete(bookmark).Error
}

func (r *InteractionRepository) GetTweetLikeByUserAndTweet(ctx context.Context, userID uuid.UUID, tweetID uuid.UUID) ([]string, error) {
	var likes []string
	if err := r.db.Model(&entities.Like{}).Where("tweet_id = ? and liked_by = ?", tweetID, userID).First(&likes).Error; err != nil {
		return nil, err
	}
	return likes, nil
}

func (r *InteractionRepository) GetTweetBookmarksByUserAndTweet(ctx context.Context, userID uuid.UUID, tweetID uuid.UUID) ([]string, error) {
	var bookmarks []string
	if err := r.db.Model(&entities.Bookmark{}).Where("tweet_id = ? and bookmarked_by = ?", tweetID, userID).First(&bookmarks).Error; err != nil {
		return nil, err
	}
	return bookmarks, nil
}
