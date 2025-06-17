package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/domain/entities"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TweetRepository struct {
	Database *gorm.DB
}

func NewTweetRepository(db *gorm.DB) *TweetRepository {
	return &TweetRepository{
		Database: db,
	}
}

func (r *TweetRepository) GetTweets(ctx context.Context, category []string, communityId string, repliedTo *string, cursor *time.Time, limit int, userId *string, tweetIds []string, mediaOnly bool, orderDescBy string, orderAscBy string, userIds []string, bySearch bool, query string) ([]entities.FullTweet, error) {
	var tweets []entities.Tweet

	tx := r.Database.Table("tweets")

	if len(category) > 0 {
		tx = tx.Where("tweets.category @> ?", pq.Array(category))
	} else {
		tx = tx.Where("tweets.category = '{}' OR tweets.category IS NULL")
	}

	if len(communityId) > 0 {
		tx = tx.Where("tweets.community = ?", communityId)
	} else {
		tx = tx.Where("tweets.community = '' OR tweets.community IS NULL")
	}

	if repliedTo != nil && *repliedTo != "" && *repliedTo != "any" {
		tx = tx.Where("tweets.replied_to = ?", repliedTo)
	} else if repliedTo == nil || *repliedTo == "" {
		tx = tx.Where("tweets.replied_to = '' OR tweets.replied_to IS NULL")
	}

	if cursor != nil {
		tx = tx.Where("tweets.created_at < ?", cursor)
	}

	if len(tweetIds) > 0 {
		tx = tx.Where("tweets.tweet_id IN ?", tweetIds)
	}

	if len(userIds) > 0 {
		tx = tx.Where("tweets.user_id IN ?", userIds)
	}

	if userId != nil {
		tx = tx.Where("tweets.user_id = ?", userId)
	}

	if mediaOnly {
		tx = tx.Joins("JOIN tweets.tweet_messages ON tweets.tweet_id = tweet_messages.tweet_id").Where("tweet_type = 'message'").Where("tweet_messages.media IS NOT NULL").Where("array_length(tweet_messages.media, 1) > 0")
	}

	if bySearch {
		if bySearch {
			tx = tx.
				Joins("LEFT JOIN tweet_messages ON tweets.tweet_id = tweet_messages.tweet_id").
				Joins("LEFT JOIN tweet_polls ON tweets.tweet_id = tweet_polls.tweet_id").
				Where(`EXISTS (
						SELECT 1
						FROM REGEXP_SPLIT_TO_TABLE(LOWER(COALESCE(tweet_messages.content, tweet_polls.content)), '\s+') AS token,
							REGEXP_SPLIT_TO_TABLE(LOWER(?), '\s+') AS token_title
						WHERE damerau_levenshtein(LOWER(token_title), token) < ?
					)`, query, 3)
		}
	}

	if orderDescBy != "" {
		tx = tx.Order(clause.OrderByColumn{
			Column: clause.Column{Name: orderDescBy},
			Desc:   true,
		})
	}

	if orderAscBy != "" {
		tx = tx.Order(clause.OrderByColumn{
			Column: clause.Column{Name: orderAscBy},
			Desc:   false,
		})
	}

	tx = tx.Order("created_at DESC").Limit(limit)

	err := tx.Find(&tweets).Error
	if err != nil {
		log.Print(err)
		return nil, err
	}

	fullTweets := make([]entities.FullTweet, 0)
	for _, tweet := range tweets {
		fullTweet := &entities.FullTweet{
			Tweet: tweet,
		}

		if tweet.TweetType == "message" {
			var tweetMessage entities.TweetMessage
			err = r.Database.Model(&entities.TweetMessage{}).Where("tweet_id = ?", tweet.TweetID).First(&tweetMessage).Error
			if err == nil {
				fullTweet.TweetMessage = &tweetMessage
			} else {
				log.Printf("%v does not exist", tweet.TweetID)
			}
		} else if tweet.TweetType == "poll" {
			var tweetPoll entities.TweetPoll
			err = r.Database.Model(&entities.TweetPoll{}).Where("tweet_id = ?", tweet.TweetID).First(&tweetPoll).Error
			if err == nil {
				fullTweet.TweetPoll = &tweetPoll
			} else {
				log.Printf("%v does not exist", tweet.TweetID)
			}
		} else if tweet.TweetType == "retweet" {
			var retweet entities.Retweet
			err = r.Database.Model(&entities.Retweet{}).Where("tweet_id = ?", tweet.TweetID).First(&retweet).Error
			if err == nil {
				fullTweet.Retweet = &retweet
			} else {
				log.Printf("%v does not exist", tweet.TweetID)
			}
		} else {
			continue
		}

		fullTweets = append(fullTweets, *fullTweet)
	}

	return fullTweets, nil
}

func (r *TweetRepository) CreateTweet(ctx context.Context, tweet entities.FullTweet) error {
	tx := r.Database.WithContext(ctx).Begin()

	err := tx.Create(&tweet.Tweet).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	if tweet.TweetMessage != nil {
		tweet.TweetMessage.TweetID = tweet.Tweet.TweetID
		err = tx.Create(&tweet.TweetMessage).Error
		if err != nil {
			tx.Rollback()
			return err
		}
	} else if tweet.TweetPoll != nil {
		tweet.TweetPoll.TweetID = tweet.Tweet.TweetID
		err = tx.Create(&tweet.TweetPoll).Error
		if err != nil {
			tx.Rollback()
			return err
		}
	} else if tweet.Retweet != nil {
		tweet.Retweet.TweetID = tweet.Tweet.TweetID
		err = tx.Create(&tweet.Retweet).Error
		if err != nil {
			tx.Rollback()
			return err
		}
	} else {
		tx.Rollback()
		return status.Error(codes.Canceled, "request invalid")
	}

	if tweet.Tweet.RepliedTo != nil {
		err := tx.Model(&entities.Tweet{}).Where("tweet_id = ?", tweet.Tweet.RepliedTo).Update("replies_count", gorm.Expr("replies_count + 1")).Error
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return status.Error(codes.Aborted, fmt.Sprintf("tweet insertion failed: %v", err))
	}

	return nil
}

func (r *TweetRepository) GetTweetById(ctx context.Context, tweetId uuid.UUID) (*entities.FullTweet, error) {
	tweet := entities.Tweet{
		TweetID: tweetId,
	}

	err := r.Database.First(&tweet).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "tweet not found")
	} else if err != nil {
		return nil, err
	}

	fullTweet := &entities.FullTweet{
		Tweet: tweet,
	}

	if tweet.TweetType == "message" {
		var tweetMessage entities.TweetMessage
		err = r.Database.Where("tweet_id = ?", tweet.TweetID).First(&tweetMessage).Error
		if err == nil {
			fullTweet.TweetMessage = &tweetMessage
		}
	} else if tweet.TweetType == "poll" {
		var tweetPoll entities.TweetPoll
		err = r.Database.Where("tweet_id = ?", tweet.TweetID).First(&tweetPoll).Error
		if err == nil {
			fullTweet.TweetPoll = &tweetPoll
		}
	} else if tweet.TweetType == "retweet" {
		var retweet entities.Retweet
		err = r.Database.Where("tweet_id = ?", tweet.TweetID).First(&retweet).Error
		if err == nil {
			fullTweet.Retweet = &retweet
		}
	} else {
		return nil, status.Error(codes.InvalidArgument, "tweet type invalid")
	}

	return fullTweet, nil
}

func (r *TweetRepository) Retweet(ctx context.Context, tweetId uuid.UUID, userId uuid.UUID) error {
	var existingRetweet entities.Retweet

	err := r.Database.Where("tweet_id IN (SELECT tweet_id FROM tweets WHERE user_id = ? AND tweet_type = 'retweet')", userId).Where("reposted_tweet = ?", tweetId).First(&existingRetweet).Error

	if err == nil {
		var tweet entities.Tweet

		err := r.Database.Unscoped().Where("tweet_id = ?", existingRetweet.TweetID).Where("user_id = ?", userId).First(&tweet).Error
		if err != nil {
			return err
		}

		if tweet.DeletedAt.Time.IsZero() {
			tx := r.Database.Begin()
			err = tx.Delete(&tweet).Error
			if err != nil {
				tx.Rollback()
				return err
			}

			err = tx.Model(&entities.Tweet{}).Where("tweet_id = ?", tweetId).Update("retweet_count", gorm.Expr("retweet_count - 1")).Error
			if err != nil {
				tx.Rollback()
				return err
			}

			tx.Commit()
		} else {
			tx := r.Database.Begin()
			err = tx.Unscoped().Model(&tweet).Update("DeletedAt", nil).Error
			if err != nil {
				tx.Rollback()
				return err
			}

			err = tx.Model(&entities.Tweet{}).Where("tweet_id = ?", tweetId).Update("retweet_count", gorm.Expr("retweet_count + 1")).Error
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

	repostId := uuid.New()

	retweet := entities.FullTweet{
		Tweet: entities.Tweet{
			TweetID:         repostId,
			UserID:          userId,
			TweetType:       "retweet",
			IsAdvertisement: false,
		},
		Retweet: &entities.Retweet{
			TweetID:       repostId,
			RepostedTweet: tweetId,
		},
	}

	tx := r.Database.Begin()

	err = tx.Create(&retweet.Tweet).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Create(&retweet.Retweet).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Model(&entities.Tweet{}).Where("tweet_id = ?", tweetId).Update("retweet_count", gorm.Expr("retweet_count + 1")).Error
	if err != nil {
		return err
	}

	err = tx.Commit().Error
	if err != nil {
		return err
	}

	return nil
}

func (r *TweetRepository) LikeTweet(ctx context.Context, tweetId uuid.UUID) error {
	tx := r.Database.Begin()

	err := tx.Model(&entities.Tweet{}).Where("tweet_id = ?", tweetId).Update("likes_count", gorm.Expr("likes_count + 1")).Error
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

func (r *TweetRepository) UnlikeTweet(ctx context.Context, tweetId uuid.UUID) error {
	tx := r.Database.Begin()

	err := tx.Model(&entities.Tweet{}).Where("tweet_id = ?", tweetId).Update("likes_count", gorm.Expr("likes_count - 1")).Error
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

func (r *TweetRepository) CreateTweetCategory(ctx context.Context, cat entities.TweetCategory) error {
	return r.Database.Create(&cat).Error
}

func (r *TweetRepository) UpdateTweetCategory(ctx context.Context, categoryId int, categoryName string) error {
	return r.Database.Where("categoryId = ?", categoryId).Update("category_name = ?", categoryName).Error
}

func (r *TweetRepository) DeleteTweetCategory(ctx context.Context, categoryId int) error {
	return r.Database.Where("category_id = ?", categoryId).Delete(&entities.TweetCategory{}).Error
}

func (r *TweetRepository) GetAllTweetCategory(ctx context.Context) ([]entities.TweetCategory, error) {
	cat := make([]entities.TweetCategory, 0)
	err := r.Database.Find(&cat).Error

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	return cat, nil
}

func (r *TweetRepository) UpdateOrCreateHashtags(ctx context.Context, hashtag string, tweetId uuid.UUID) error {
	var ht entities.RichText

	err := r.Database.Where("hashtag = ?", hashtag).First(&ht).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		tx := r.Database.WithContext(ctx).Begin()

		err := tx.Create(&entities.RichText{
			Hashtag: hashtag,
		}).Error
		if err != nil {
			tx.Rollback()
			return err
		}

		var tag entities.RichText
		err = tx.Where("hashtag = ?", hashtag).First(&tag).Error
		if err != nil {
			return err
		}

		err = tx.Create(&entities.TweetHashtags{
			TweetId:   tweetId,
			HashtagId: tag.HashtagId,
		}).Error
		if err != nil {
			tx.Rollback()
			return err
		}

		return tx.Commit().Error
	} else {
		tx := r.Database.WithContext(ctx).Begin()

		err := tx.Model(&entities.RichText{}).Where("hashtag_id = ?", ht.HashtagId).Update("tweet_count", gorm.Expr("tweet_count + 1")).Error
		if err != nil {
			tx.Rollback()
			return err
		}

		err = tx.Create(&entities.TweetHashtags{
			TweetId:   tweetId,
			HashtagId: ht.HashtagId,
		}).Error
		if err != nil {
			tx.Rollback()
			return err
		}

		return tx.Commit().Error
	}
}

func (r *TweetRepository) GetHashtags(ctx context.Context, limit int, orderDescBy string) ([]entities.RichText, error) {
	ht := make([]entities.RichText, 0)

	if orderDescBy != "" {
		err := r.Database.Limit(limit).Order(clause.OrderByColumn{
			Column: clause.Column{Name: orderDescBy},
			Desc:   true,
		}).Find(&ht).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	} else {
		err := r.Database.Limit(limit).Find(&ht).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	return ht, nil
}

func (r *TweetRepository) GetTweetsByHashtag(ctx context.Context, hashtag string) ([]entities.TweetHashtags, error) {
	th := make([]entities.TweetHashtags, 0)

	err := r.Database.Where("hashtag = ?", hashtag).Find(&th).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	return th, nil
}

func (r *TweetRepository) DeleteTweet(ctx context.Context, tweetId uuid.UUID, userId uuid.UUID) error {
	tweet, err := r.GetTweetById(ctx, tweetId)
	if err != nil {
		return err
	}

	canDelete := false

	if tweet.Tweet.UserID == userId {
		canDelete = true
	} else if tweet.Tweet.RepliedTo != nil {
		originalTweet, err := r.GetTweetById(ctx, *tweet.Tweet.RepliedTo)
		if err == nil && originalTweet.Tweet.UserID == userId {
			canDelete = true
		}
	}

	if !canDelete {
		return status.Error(codes.PermissionDenied, "user can only delete their own tweets or replies to their tweets")
	}

	tx := r.Database.WithContext(ctx).Begin()

	var hashtags []entities.TweetHashtags
	err = tx.Where("tweet_id = ?", tweetId).Find(&hashtags).Error
	if err == nil {
		for _, hashtag := range hashtags {
			err = tx.Model(&entities.RichText{}).Where("hashtag_id = ?", hashtag.HashtagId).Update("tweet_count", gorm.Expr("tweet_count - 1")).Error
			if err != nil {
				tx.Rollback()
				return status.Error(codes.Internal, fmt.Sprintf("failed to update hashtag count: %v", err))
			}
		}

		err = tx.Delete(&entities.TweetHashtags{}, "tweet_id = ?", tweetId).Error
		if err != nil {
			tx.Rollback()
			return status.Error(codes.Internal, fmt.Sprintf("failed to delete hashtag associations: %v", err))
		}
	}

	if tweet.TweetMessage != nil {
		err = tx.Delete(&entities.TweetMessage{}, "tweet_id = ?", tweetId).Error
		if err != nil {
			tx.Rollback()
			return status.Error(codes.Internal, fmt.Sprintf("failed to delete tweet message: %v", err))
		}
	} else if tweet.TweetPoll != nil {
		err = tx.Delete(&entities.TweetPoll{}, "tweet_id = ?", tweetId).Error
		if err != nil {
			tx.Rollback()
			return status.Error(codes.Internal, fmt.Sprintf("failed to delete tweet poll: %v", err))
		}
	} else if tweet.Retweet != nil {
		err = tx.Delete(&entities.Retweet{}, "tweet_id = ?", tweetId).Error
		if err != nil {
			tx.Rollback()
			return status.Error(codes.Internal, fmt.Sprintf("failed to delete retweet: %v", err))
		}

		err = tx.Model(&entities.Tweet{}).Where("tweet_id = ?", tweet.Retweet.RepostedTweet).Update("retweet_count", gorm.Expr("retweet_count - 1")).Error
		if err != nil {
			tx.Rollback()
			return status.Error(codes.Internal, fmt.Sprintf("failed to update retweet count: %v", err))
		}
	}

	if tweet.Tweet.RepliedTo != nil {
		err = tx.Model(&entities.Tweet{}).Where("tweet_id = ?", tweet.Tweet.RepliedTo).Update("replies_count", gorm.Expr("replies_count - 1")).Error
		if err != nil {
			tx.Rollback()
			return status.Error(codes.Internal, fmt.Sprintf("failed to update replies count: %v", err))
		}
	}

	err = tx.Delete(&tweet.Tweet).Error
	if err != nil {
		tx.Rollback()
		return status.Error(codes.Internal, fmt.Sprintf("failed to delete tweet: %v", err))
	}

	err = tx.Commit().Error
	if err != nil {
		return status.Error(codes.Aborted, fmt.Sprintf("tweet deletion failed: %v", err))
	}

	return nil
}
