package controller

import (
	"context"
	"log"
	"time"

	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/domain/entities"
	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/tweet-service/pb/media"
	"github.com/RyeT7/WEB-RU-242/tweet-service/pb/tweet"
	user "github.com/RyeT7/WEB-RU-242/tweet-service/pb/users"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type TweetGRPCHandler struct {
	tweetRepository repository.TweetRepository
	userClient      services.UserServiceClient
	mediaClient     services.MediaServiceClient
	tweet.UnimplementedTweetServiceServer
}

func NewTweetGRPCHandler(grpc *grpc.Server, tweetRepository repository.TweetRepository, user services.UserServiceClient, media services.MediaServiceClient) {
	gRPCHandler := &TweetGRPCHandler{
		tweetRepository: tweetRepository,
		userClient:      user,
		mediaClient:     media,
	}

	tweet.RegisterTweetServiceServer(grpc, gRPCHandler)
}

func (h *TweetGRPCHandler) Retweet(ctx context.Context, req *tweet.RetweetRequest) (*tweet.RetweetResponse, error) {
	tweetId, err := uuid.Parse(req.TweetId)
	if err != nil {
		return nil, err
	}

	userId, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	err = h.tweetRepository.Retweet(ctx, tweetId, userId)
	if err != nil {
		return nil, err
	}

	retweeted, err := h.tweetRepository.GetTweetById(ctx, tweetId)
	if err != nil {
		return nil, err
	}

	userReq := &user.GetUserRequest{
		UserID: retweeted.Tweet.UserID.String(),
	}
	u, err := h.userClient.GetUser(ctx, userReq)
	if err != nil {
		return nil, err
	}

	repliedTo := ""
	if retweeted.Tweet.RepliedTo != nil {
		repliedTo = retweeted.Tweet.RepliedTo.String()
	}

	retweetedTweet := tweet.Tweet{
		TweetId:            retweeted.Tweet.TweetID.String(),
		Usernickname:       u.User.Name,
		Username:           u.User.Username,
		UserProfilePicture: u.User.ProfilePicture,
		IsVerified:         false,
		RepliedTo:          &repliedTo,
		Replies:            make([]*tweet.Tweet, 0),
		IsAdvertisement:    false,
		LikeCount:          int64(retweeted.Tweet.LikesCount),
		ReplyCount:         int64(retweeted.Tweet.RepliesCount),
		RetweetCount:       int64(retweeted.Tweet.RetweetCount),
		CreatedAt:          timestamppb.New(retweeted.Tweet.CreatedAt),
	}

	if retweeted.TweetMessage != nil {
		retweetedTweet.TweetType = &tweet.Tweet_TweetMessage{
			TweetMessage: &tweet.TweetMessage{
				Content: retweeted.TweetMessage.Content,
				Media:   retweeted.TweetMessage.Media,
			},
		}
	} else if retweeted.TweetPoll != nil {
		option3count := int64(*retweetedTweet.GetTweetPoll().Option3Count)
		option4count := int64(*retweetedTweet.GetTweetPoll().Option4Count)

		retweetedTweet.TweetType = &tweet.Tweet_TweetPoll{
			TweetPoll: &tweet.TweetPoll{
				Content:      retweeted.TweetPoll.Content,
				Participants: *retweeted.TweetPoll.Participants,
				Option1:      retweeted.TweetPoll.Option1,
				Option1Count: int64(retweeted.TweetPoll.Option1Count),
				Option2:      retweeted.TweetPoll.Option1,
				Option2Count: int64(retweeted.TweetPoll.Option2Count),
				Option3:      retweeted.TweetPoll.Option3,
				Option3Count: &option3count,
				Option4:      retweeted.TweetPoll.Option4,
				Option4Count: &option4count,
			},
		}
	}

	return &tweet.RetweetResponse{
		Status:  true,
		Ogtweet: &retweetedTweet,
	}, nil
}

func (h *TweetGRPCHandler) GetTweets(ctx context.Context, req *tweet.GetTweetsRequest) (*tweet.GetTweetsResponse, error) {
	var repliedToUuid *uuid.UUID
	if req.RepliesTo != nil && *req.RepliesTo != "" {
		parsedUuid, err := uuid.Parse(*req.RepliesTo)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "replied to is not a uuid")
		}
		repliedToUuid = &parsedUuid
	}

	var cursor *time.Time
	if req.Cursor != nil {
		temp := req.Cursor.AsTime()
		cursor = &temp
	} else {
		cursor = nil
	}

	var tweets []entities.FullTweet
	var err error
	if req.FilterByUser == true {
		tweets, err = h.tweetRepository.GetTweets(ctx, req.Category, req.CommunityId, repliedToUuid, cursor, int(req.Limit), &req.UserId)
	} else {
		tweets, err = h.tweetRepository.GetTweets(ctx, req.Category, req.CommunityId, repliedToUuid, cursor, int(req.Limit), nil)
	}
	if err != nil {
		return nil, err
	}

	resp := make([]*tweet.Tweet, 0)

	for _, t := range tweets {
		userReq := &user.GetUserRequest{
			UserID: t.Tweet.UserID.String(),
		}

		u, err := h.userClient.GetUser(ctx, userReq)
		if err != nil {
			log.Printf("user %v not found", t.Tweet.UserID)
			continue
		}

		repliedToResp := ""
		if t.Tweet.RepliedTo != nil {
			repliedToResp = t.Tweet.RepliedTo.String()
		}

		var res *tweet.Tweet
		if t.Tweet.TweetType == "message" {
			res = &tweet.Tweet{
				TweetId:            t.Tweet.TweetID.String(),
				Usernickname:       u.User.Name,
				Username:           u.User.Username,
				UserProfilePicture: u.User.ProfilePicture,
				IsVerified:         false,
				RepliedTo:          &repliedToResp,
				TweetType: &tweet.Tweet_TweetMessage{
					TweetMessage: &tweet.TweetMessage{
						Content: t.TweetMessage.Content,
						Media:   t.TweetMessage.Media,
					},
				},
				Replies:         make([]*tweet.Tweet, 0),
				IsAdvertisement: t.Tweet.IsAdvertisement,
				LikeCount:       int64(t.Tweet.LikesCount),
				ReplyCount:      int64(t.Tweet.RepliesCount),
				RetweetCount:    int64(t.Tweet.RetweetCount),
				CreatedAt:       timestamppb.New(t.Tweet.CreatedAt),
			}
		} else if t.Tweet.TweetType == "poll" {
			var option3Count *int64
			if t.TweetPoll.Option3Count != nil {
				val := int64(*t.TweetPoll.Option3Count)
				option3Count = &val
			}

			var option4Count *int64
			if t.TweetPoll.Option4Count != nil {
				val := int64(*t.TweetPoll.Option4Count)
				option4Count = &val
			}

			res = &tweet.Tweet{
				TweetId:            t.Tweet.TweetID.String(),
				Usernickname:       u.User.Name,
				Username:           u.User.Username,
				UserProfilePicture: u.User.ProfilePicture,
				IsVerified:         false,
				RepliedTo:          &repliedToResp,
				TweetType: &tweet.Tweet_TweetPoll{
					TweetPoll: &tweet.TweetPoll{
						Content:      t.TweetPoll.Content,
						Participants: *t.TweetPoll.Participants,
						Option1:      t.TweetPoll.Option1,
						Option1Count: int64(t.TweetPoll.Option1Count),
						Option2:      t.TweetPoll.Option2,
						Option2Count: int64(t.TweetPoll.Option2Count),
						Option3:      t.TweetPoll.Option3,
						Option3Count: option3Count,
						Option4:      t.TweetPoll.Option4,
						Option4Count: option4Count,
					},
				},
				Replies:         make([]*tweet.Tweet, 0),
				IsAdvertisement: t.Tweet.IsAdvertisement,
				LikeCount:       int64(t.Tweet.LikesCount),
				ReplyCount:      int64(t.Tweet.RepliesCount),
				RetweetCount:    int64(t.Tweet.RetweetCount),
				CreatedAt:       timestamppb.New(t.Tweet.CreatedAt),
			}
		} else if t.Tweet.TweetType == "retweet" {
			repost, err := h.tweetRepository.GetTweetById(ctx, t.Retweet.RepostedTweet)
			if err != nil {
				continue
			}

			userRepostReq := &user.GetUserRequest{
				UserID: repost.Tweet.UserID.String(),
			}
			userRepost, err := h.userClient.GetUser(ctx, userRepostReq)
			if err != nil {
				continue
			}

			var retweetContent string = ""
			var retweetMedia []string = make([]string, 0)
			if repost.Tweet.TweetType == "message" {
				retweetContent = repost.TweetMessage.Content
				retweetMedia = repost.TweetMessage.Media
			}

			res = &tweet.Tweet{
				TweetId:            t.Tweet.TweetID.String(),
				Usernickname:       u.User.Name,
				Username:           u.User.Username,
				UserProfilePicture: u.User.ProfilePicture,
				IsVerified:         false,
				RepliedTo:          &repliedToResp,
				TweetType: &tweet.Tweet_Retweet{
					Retweet: &tweet.Retweet{
						RepostedTweetId:              t.Retweet.RepostedTweet.String(),
						RepostedTweetUsernickname:    userRepost.User.Username,
						RepostedTweetUsername:        userRepost.User.Username,
						RepostedTweetProfilePicture:  userRepost.User.ProfilePicture,
						RepostedTweetIsVerified:      false,
						RepostedTweetIsAdvertisement: repost.Tweet.IsAdvertisement,
						RepostedTweetContent:         retweetContent,
						RepostedTweetMedia:           retweetMedia,
						RepostedTweetLikes:           int64(repost.Tweet.LikesCount),
						RepostedTweetComments:        int64(repost.Tweet.RepliesCount),
						RepostedTweetReposts:         int64(repost.Tweet.RetweetCount),
						UserReposted:                 req.UserId == t.Tweet.UserID.String(),
					},
				},
				Replies:         make([]*tweet.Tweet, 0),
				IsAdvertisement: t.Tweet.IsAdvertisement,
				LikeCount:       int64(t.Tweet.LikesCount),
				ReplyCount:      int64(t.Tweet.RepliesCount),
				RetweetCount:    int64(t.Tweet.RetweetCount),
				CreatedAt:       timestamppb.New(t.Tweet.CreatedAt),
			}
		} else {
			log.Printf("tweet with id %v does not exist", t.Tweet.TweetID)
			continue
		}

		resp = append(resp, res)
	}

	var nextCursor *timestamppb.Timestamp
	if len(resp) > 0 {
		lastTweet := resp[len(resp)-1]
		nextCursor = lastTweet.CreatedAt
	}

	return &tweet.GetTweetsResponse{
		Status:     true,
		Tweets:     resp,
		NextCursor: nextCursor,
	}, nil
}

func (h *TweetGRPCHandler) CreateTweet(ctx context.Context, req *tweet.CreateTweetRequest) (*tweet.CreateTweetResponse, error) {
	var reqT entities.FullTweet

	tweetId := uuid.New()

	userId, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}

	var repliedTo *uuid.UUID = nil
	if req.RepliedTo != nil {
		parse, err := uuid.Parse(*req.RepliedTo)
		if err != nil {
			return nil, err
		}
		repliedTo = &parse
	}

	tw := entities.Tweet{
		TweetID:         tweetId,
		UserID:          userId,
		Category:        req.Category,
		RepliedTo:       repliedTo,
		IsAdvertisement: req.IsAdvertisement,
		Community:       req.Community,
		LikesCount:      0,
		RepliesCount:    0,
		RetweetCount:    0,
	}

	if req.GetTweetMessageRequest() != nil {
		var medias []string
		if len(req.GetTweetMessageRequest().Medias) > 0 {
			for i, m := range req.GetTweetMessageRequest().Medias {
				reqM := &media.UploadTweetMediaRequest{
					UserID:      req.UserId,
					TweetID:     tweetId.String(),
					Index:       int64(i),
					Media:       m.Media,
					ContentType: m.Type,
				}
				med, err := h.mediaClient.UploadTweetMedia(ctx, reqM)
				if err != nil {
					log.Panic(err)
				}
				medias = append(medias, med.MediaURL)
			}
		}

		tw.TweetType = "message"

		reqT = entities.FullTweet{
			Tweet: tw,
			TweetMessage: &entities.TweetMessage{
				TweetID: tweetId,
				Content: req.GetTweetMessageRequest().Content,
				Media:   medias,
			},
		}
	} else if req.GetTweetPollRequest() != nil {
		tw.TweetType = "poll"

		reqT = entities.FullTweet{
			Tweet: tw,
			TweetPoll: &entities.TweetPoll{
				TweetID:      tweetId,
				Content:      req.GetTweetPollRequest().Content,
				Participants: &req.GetTweetPollRequest().Participants,
				Option1:      req.GetTweetPollRequest().Option1,
				Option1Count: 0,
				Option2:      req.GetTweetPollRequest().Option2,
				Option2Count: 0,
				Option3:      req.GetTweetPollRequest().Option3,
				Option3Count: new(int),
				Option4:      req.GetTweetPollRequest().Option4,
				Option4Count: new(int),
			},
		}
	} else if req.GetRetweetRequest() != nil {
		tw.TweetType = "retweet"

		retweetid, err := uuid.Parse(req.GetRetweetRequest().TweetId)
		if err != nil {
			return nil, err
		}

		reqT = entities.FullTweet{
			Tweet: tw,
			Retweet: &entities.Retweet{
				TweetID:       tweetId,
				RepostedTweet: retweetid,
			},
		}
	} else {
		return nil, status.Error(codes.InvalidArgument, "invalid data for tweet creation")
	}

	err = h.tweetRepository.CreateTweet(ctx, reqT)
	if err != nil {
		return nil, err
	}

	return &tweet.CreateTweetResponse{
		Status: true,
	}, nil
}

func (h *TweetGRPCHandler) GetTweetById(ctx context.Context, req *tweet.GetTweetByIDRequest) (*tweet.GetTweetByIDResponse, error) {
	tweetId, err := uuid.Parse(req.TweetId)
	if err != nil {
		return nil, err
	}

	t, err := h.tweetRepository.GetTweetById(ctx, tweetId)
	if err != nil {
		return nil, err
	}

	userReq := &user.GetUserRequest{
		UserID: t.Tweet.UserID.String(),
	}

	u, err := h.userClient.GetUser(ctx, userReq)
	if err != nil {
		return nil, err
	}

	repliedToResp := ""
	if t.Tweet.RepliedTo != nil {
		repliedToResp = t.Tweet.RepliedTo.String()
	}

	var res *tweet.Tweet
	if t.Tweet.TweetType == "message" {
		res = &tweet.Tweet{
			TweetId:            t.Tweet.TweetID.String(),
			Usernickname:       u.User.Name,
			Username:           u.User.Username,
			UserProfilePicture: u.User.ProfilePicture,
			IsVerified:         false,
			RepliedTo:          &repliedToResp,
			TweetType: &tweet.Tweet_TweetMessage{
				TweetMessage: &tweet.TweetMessage{
					Content: t.TweetMessage.Content,
					Media:   t.TweetMessage.Media,
				},
			},
			Replies:         make([]*tweet.Tweet, 0),
			IsAdvertisement: t.Tweet.IsAdvertisement,
			LikeCount:       int64(t.Tweet.LikesCount),
			ReplyCount:      int64(t.Tweet.RepliesCount),
			RetweetCount:    int64(t.Tweet.RetweetCount),
			CreatedAt:       timestamppb.New(t.Tweet.CreatedAt),
		}
	} else if t.Tweet.TweetType == "poll" {
		var option3Count *int64
		if t.TweetPoll.Option3Count != nil {
			val := int64(*t.TweetPoll.Option3Count)
			option3Count = &val
		}

		var option4Count *int64
		if t.TweetPoll.Option4Count != nil {
			val := int64(*t.TweetPoll.Option4Count)
			option4Count = &val
		}

		res = &tweet.Tweet{
			TweetId:            t.Tweet.TweetID.String(),
			Usernickname:       u.User.Name,
			Username:           u.User.Username,
			UserProfilePicture: u.User.ProfilePicture,
			IsVerified:         false,
			RepliedTo:          &repliedToResp,
			TweetType: &tweet.Tweet_TweetPoll{
				TweetPoll: &tweet.TweetPoll{
					Content:      t.TweetPoll.Content,
					Participants: *t.TweetPoll.Participants,
					Option1:      t.TweetPoll.Option1,
					Option1Count: int64(t.TweetPoll.Option1Count),
					Option2:      t.TweetPoll.Option2,
					Option2Count: int64(t.TweetPoll.Option2Count),
					Option3:      t.TweetPoll.Option3,
					Option3Count: option3Count,
					Option4:      t.TweetPoll.Option4,
					Option4Count: option4Count,
				},
			},
			Replies:         make([]*tweet.Tweet, 0),
			IsAdvertisement: t.Tweet.IsAdvertisement,
			LikeCount:       int64(t.Tweet.LikesCount),
			ReplyCount:      int64(t.Tweet.RepliesCount),
			RetweetCount:    int64(t.Tweet.RetweetCount),
			CreatedAt:       timestamppb.New(t.Tweet.CreatedAt),
		}
	} else if t.Tweet.TweetType == "retweet" {
		repost, err := h.tweetRepository.GetTweetById(ctx, t.Retweet.RepostedTweet)
		if err != nil {
			return nil, err
		}

		userRepostReq := &user.GetUserRequest{
			UserID: repost.Tweet.UserID.String(),
		}
		userRepost, err := h.userClient.GetUser(ctx, userRepostReq)
		if err != nil {
			return nil, err
		}

		if repost.Tweet.TweetType == "message" {
			res = &tweet.Tweet{
				TweetId:            repost.Tweet.TweetID.String(),
				Usernickname:       userRepost.User.Name,
				Username:           userRepost.User.Username,
				UserProfilePicture: userRepost.User.ProfilePicture,
				IsVerified:         false,
				RepliedTo:          &repliedToResp,
				TweetType: &tweet.Tweet_TweetMessage{
					TweetMessage: &tweet.TweetMessage{
						Content: repost.TweetMessage.Content,
						Media:   repost.TweetMessage.Media,
					},
				},
				Replies:         make([]*tweet.Tweet, 0),
				IsAdvertisement: repost.Tweet.IsAdvertisement,
				LikeCount:       int64(repost.Tweet.LikesCount),
				ReplyCount:      int64(repost.Tweet.RepliesCount),
				RetweetCount:    int64(repost.Tweet.RetweetCount),
				CreatedAt:       timestamppb.New(repost.Tweet.CreatedAt),
			}
		} else if repost.Tweet.TweetType == "poll" {
			var option3Count *int64
			if repost.TweetPoll.Option3Count != nil {
				val := int64(*repost.TweetPoll.Option3Count)
				option3Count = &val
			}

			var option4Count *int64
			if repost.TweetPoll.Option4Count != nil {
				val := int64(*repost.TweetPoll.Option4Count)
				option4Count = &val
			}

			res = &tweet.Tweet{
				TweetId:            repost.Tweet.TweetID.String(),
				Usernickname:       userRepost.User.Name,
				Username:           userRepost.User.Username,
				UserProfilePicture: userRepost.User.ProfilePicture,
				IsVerified:         false,
				RepliedTo:          &repliedToResp,
				TweetType: &tweet.Tweet_TweetPoll{
					TweetPoll: &tweet.TweetPoll{
						Content:      repost.TweetPoll.Content,
						Participants: *repost.TweetPoll.Participants,
						Option1:      repost.TweetPoll.Option1,
						Option1Count: int64(repost.TweetPoll.Option1Count),
						Option2:      repost.TweetPoll.Option2,
						Option2Count: int64(repost.TweetPoll.Option2Count),
						Option3:      repost.TweetPoll.Option3,
						Option3Count: option3Count,
						Option4:      repost.TweetPoll.Option4,
						Option4Count: option4Count,
					},
				},
				Replies:         make([]*tweet.Tweet, 0),
				IsAdvertisement: repost.Tweet.IsAdvertisement,
				LikeCount:       int64(repost.Tweet.LikesCount),
				ReplyCount:      int64(repost.Tweet.RepliesCount),
				RetweetCount:    int64(repost.Tweet.RetweetCount),
				CreatedAt:       timestamppb.New(repost.Tweet.CreatedAt),
			}
		}

	}

	return &tweet.GetTweetByIDResponse{
		Status: true,
		Tweet:  res,
	}, nil
}
