package repository

import (
	"context"
	"errors"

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
	var existingLike entities.Like

	err := r.db.Unscoped().Where("liked_by = ? AND tweet_id = ?", like.LikedBy, like.TweetID).First(&existingLike).Error
	if err == nil {
		if !existingLike.DeletedAt.Time.IsZero() {
			tx := r.db.Begin()
			err = tx.Unscoped().Model(&existingLike).Update("DeletedAt", nil).Error
			if err != nil {
				tx.Rollback()
				return err
			}
			tx.Commit()
			return nil
		}
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.db.Create(like).Error
	}

	return err
}

func (r *InteractionRepository) BookmarkTweet(ctx context.Context, bookmark *entities.Bookmark) error {
	var existingBookmark entities.Bookmark

	err := r.db.Unscoped().Where("bookmarked_by = ? AND tweet_id = ?", bookmark.BookmarkedBy, bookmark.TweetID).First(&existingBookmark).Error
	if err == nil {
		if !existingBookmark.DeletedAt.Time.IsZero() {
			tx := r.db.Begin()
			err = tx.Unscoped().Model(&existingBookmark).Update("DeletedAt", nil).Error
			if err != nil {
				tx.Rollback()
				return err
			}
			tx.Commit()
			return nil
		}
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.db.Create(bookmark).Error
	}

	return err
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

func (r *InteractionRepository) GetTweetLikeByUserAndTweet(ctx context.Context, userID uuid.UUID, tweetID uuid.UUID) (*entities.Like, error) {
	var likes entities.Like

	err := r.db.Model(&entities.Like{}).Where("tweet_id = ? and liked_by = ?", tweetID, userID).First(&likes).Error

	if err != nil {
		return nil, err
	}

	return &likes, nil
}

func (r *InteractionRepository) GetTweetBookmarksByUserAndTweet(ctx context.Context, userID uuid.UUID, tweetID uuid.UUID) (*entities.Bookmark, error) {
	var bookmarks entities.Bookmark

	err := r.db.Model(&entities.Bookmark{}).Where("tweet_id = ? and bookmarked_by = ?", tweetID, userID).First(&bookmarks).Error

	if err != nil {
		return nil, err
	}
	return &bookmarks, nil
}

func (r *InteractionRepository) FollowUser(ctx context.Context, userId uuid.UUID, followingId uuid.UUID) error {
	var existingFollow entities.Follow

	err := r.db.Where("user_id = ? AND following_id = ?", userId, followingId).First(&existingFollow).Error

	if err == nil {
		var follow entities.Follow

		if err := r.db.Unscoped().Where("user_id = ? AND following_id = ?", userId, followingId).First(&follow).Error; err != nil {
			return err
		}

		if follow.DeletedAt.Time.IsZero() {
			tx := r.db.Begin()
			err = tx.Delete(&follow).Error
			if err != nil {
				tx.Rollback()
				return err
			}

			tx.Commit()
		} else {
			tx := r.db.Begin()
			err = tx.Unscoped().Model(&follow).Update("DeletedAt", nil).Error
			if err != nil {
				tx.Rollback()
				return err
			}

			tx.Commit()
		}

		return nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	follow := &entities.Follow{
		FollowID:    uuid.New(),
		UserID:      userId,
		FollowingID: followingId,
	}

	tx := r.db.Begin()
	err = tx.Create(follow).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Commit().Error
	if err != nil {
		return err
	}

	return nil
}
