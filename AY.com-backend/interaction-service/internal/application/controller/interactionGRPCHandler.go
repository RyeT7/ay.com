package controller

import (
	"context"
	"errors"

	"github.com/RyeT7/WEB-RU-242/interaction-service/internal/domain/entities"
	"github.com/RyeT7/WEB-RU-242/interaction-service/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/interaction-service/pb/interaction"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type InteractionGRPCHandler struct {
	interactionRepository repository.InteractionRepository
	interaction.UnimplementedInteractionServiceServer
}

func NewInteractionGRPCHandler(grpc *grpc.Server, interactionRepository repository.InteractionRepository) {
	gRPCHandler := &InteractionGRPCHandler{
		interactionRepository: interactionRepository,
	}

	interaction.RegisterInteractionServiceServer(grpc, gRPCHandler)
}

func (h *InteractionGRPCHandler) GetUserLikes(ctx context.Context, req *interaction.GetUserLikesRequest) (*interaction.GetUserLikesResponse, error) {
	likes, err := h.interactionRepository.GetUserLikes(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get user likes: %v", err)
	}

	return &interaction.GetUserLikesResponse{
		TweetIds: likes,
	}, nil
}

func (h *InteractionGRPCHandler) GetUserBookmarks(ctx context.Context, req *interaction.GetUserBookmarksRequest) (*interaction.GetUserBookmarksResponse, error) {
	bookmarks, err := h.interactionRepository.GetUserBookmarks(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get user bookmarks: %v", err)
	}

	return &interaction.GetUserBookmarksResponse{
		TweetIds: bookmarks,
	}, nil
}

func (h *InteractionGRPCHandler) LikeTweet(ctx context.Context, req *interaction.LikeTweetRequest) (*interaction.LikeTweetResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID: %v", err)
	}

	tweetID, err := uuid.Parse(req.TweetId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tweet ID: %v", err)
	}

	likes, err := h.interactionRepository.GetTweetLikeByUserAndTweet(ctx, userID, tweetID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Errorf(codes.Internal, "failed to like tweet: %v", err)
	}

	if likes != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		err = h.interactionRepository.UnlikeTweet(ctx, userID, tweetID)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to unlike tweet: %v", err)
		}
		return &interaction.LikeTweetResponse{
			Status: true,
			Liked:  false,
		}, nil
	}

	tweetLike := entities.Like{
		LikeID:  uuid.New(),
		LikedBy: userID,
		TweetID: tweetID,
	}

	err = h.interactionRepository.LikeTweet(ctx, &tweetLike)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to like tweet: %v", err)
	}

	return &interaction.LikeTweetResponse{
		Status: true,
		Liked:  true,
	}, nil
}

func (h *InteractionGRPCHandler) BookmarkTweet(ctx context.Context, req *interaction.BookmarkTweetRequest) (*interaction.BookmarkTweetResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID: %v", err)
	}

	tweetID, err := uuid.Parse(req.TweetId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid tweet ID: %v", err)
	}

	bookmarks, err := h.interactionRepository.GetTweetBookmarksByUserAndTweet(ctx, userID, tweetID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Errorf(codes.Internal, "failed to bookmark tweet: %v", err)
	}

	if bookmarks != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		err = h.interactionRepository.UnbookmarkTweet(ctx, userID, tweetID)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to unbookmark tweet: %v", err)
		}
		return &interaction.BookmarkTweetResponse{
			Status:     true,
			Bookmarked: false,
		}, nil
	}

	tweetBookmark := entities.Bookmark{
		BookmarkID:   uuid.New(),
		BookmarkedBy: userID,
		TweetID:      tweetID,
	}

	err = h.interactionRepository.BookmarkTweet(ctx, &tweetBookmark)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to bookmark tweet: %v", err)
	}

	return &interaction.BookmarkTweetResponse{
		Status:     true,
		Bookmarked: true,
	}, nil
}

func (h *InteractionGRPCHandler) FollowUser(ctx context.Context, req *interaction.FollowUserRequest) (*interaction.FollowUserResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user ID: %v", err)
	}

	followingID, err := uuid.Parse(req.FollowingId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid following ID: %v", err)
	}

	follows, err := h.interactionRepository.GetFollowByUserAndFollowing(ctx, userID, followingID)

	if follows != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		err = h.interactionRepository.UnfollowUser(ctx, userID, followingID)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to unbookmark tweet: %v", err)
		}
		return &interaction.FollowUserResponse{
			Status:   true,
			Followed: false,
		}, nil
	}

	following := entities.Follow{
		FollowID:    uuid.New(),
		UserID:      userID,
		FollowingID: followingID,
	}

	err = h.interactionRepository.FollowUser(ctx, &following)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to follow user: %v", err)
	}

	return &interaction.FollowUserResponse{
		Status:   true,
		Followed: true,
	}, nil
}
