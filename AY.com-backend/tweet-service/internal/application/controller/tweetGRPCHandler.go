package controller

import (
	"context"
	"log"
	"time"

	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/domain/entities"
	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/tweet-service/pb/interaction"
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
	tweetRepository   repository.TweetRepository
	userClient        services.UserServiceClient
	mediaClient       services.MediaServiceClient
	interactionClient services.InteractionServiceClient
	tweet.UnimplementedTweetServiceServer
}

func NewTweetGRPCHandler(grpc *grpc.Server, tweetRepository repository.TweetRepository, user services.UserServiceClient, media services.MediaServiceClient, interaction services.InteractionServiceClient) {
	gRPCHandler := &TweetGRPCHandler{
		tweetRepository:   tweetRepository,
		userClient:        user,
		mediaClient:       media,
		interactionClient: interaction,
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
	var repliedToTweetResp tweet.Tweet
	if retweeted.Tweet.RepliedTo != nil {
		repliedToTweet, err := h.tweetRepository.GetTweetById(ctx, *retweeted.Tweet.RepliedTo)
		if err != nil {
			return nil, err
		}

		userRepliedReq := &user.GetUserRequest{
			UserID: repliedToTweet.Tweet.UserID.String(),
		}
		u, err := h.userClient.GetUser(ctx, userRepliedReq)
		if err != nil {
			return nil, err
		}

		repliedToTweetResp = tweet.Tweet{
			TweetId:            repliedToTweetResp.TweetId,
			Usernickname:       u.User.Name,
			Username:           u.User.Username,
			UserProfilePicture: u.User.ProfilePicture,
			IsVerified:         u.User.IsVerified,
			RepliedTo:          &tweet.Tweet{},
			Replies:            make([]*tweet.Tweet, 0),
			IsAdvertisement:    false,
			LikeCount:          repliedToTweetResp.LikeCount,
			ReplyCount:         repliedToTweetResp.ReplyCount,
			RetweetCount:       repliedToTweetResp.RetweetCount,
			CreatedAt:          repliedToTweetResp.CreatedAt,
		}

		if repliedToTweet.Tweet.TweetType == "message" {
			repliedToTweetResp.TweetType = &tweet.Tweet_TweetMessage{
				TweetMessage: &tweet.TweetMessage{
					Content: repliedToTweet.TweetMessage.Content,
					Media:   repliedToTweet.TweetMessage.Media,
				},
			}
		} else if repliedToTweet.Tweet.TweetType == "poll" {
			var option3Count *int64
			if repliedToTweet.TweetPoll.Option3Count != nil {
				val := int64(*repliedToTweet.TweetPoll.Option3Count)
				option3Count = &val
			}

			var option4Count *int64
			if repliedToTweet.TweetPoll.Option4Count != nil {
				val := int64(*repliedToTweet.TweetPoll.Option4Count)
				option4Count = &val
			}

			repliedToTweetResp.TweetType = &tweet.Tweet_TweetPoll{
				TweetPoll: &tweet.TweetPoll{
					Content:      repliedToTweet.TweetPoll.Content,
					Participants: *repliedToTweet.TweetPoll.Participants,
					Option1:      repliedToTweet.TweetPoll.Option1,
					Option1Count: int64(repliedToTweet.TweetPoll.Option1Count),
					Option2:      repliedToTweet.TweetPoll.Option2,
					Option2Count: int64(repliedToTweet.TweetPoll.Option2Count),
					Option3:      repliedToTweet.TweetPoll.Option3,
					Option3Count: option3Count,
					Option4:      repliedToTweet.TweetPoll.Option4,
					Option4Count: option4Count,
				},
			}
		}
	}
	retweetedTweet := tweet.Tweet{
		TweetId:            retweeted.Tweet.TweetID.String(),
		Usernickname:       u.User.Name,
		Username:           u.User.Username,
		UserProfilePicture: u.User.ProfilePicture,
		IsVerified:         u.User.IsVerified,
		RepliedTo:          &repliedToTweetResp,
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
	var cursor *time.Time
	if req.Cursor != nil {
		temp := req.Cursor.AsTime()
		cursor = &temp
	} else {
		cursor = nil
	}

	var tweets []entities.FullTweet
	var err error
	if req.MediaOnly && req.FilterByUser != "" {
		user, err := h.userClient.GetUserByUsername(ctx, &user.GetUserByUsernameRequest{
			Username: req.FilterByUser,
		})
		if err != nil {
			return nil, status.Error(codes.NotFound, "user not found")
		}

		tweets, err = h.tweetRepository.GetTweets(ctx, req.Category, req.CommunityId, req.RepliesTo, cursor, int(req.Limit), &user.User.UserID, req.TweetIds, true, req.OrderDescBy, req.OrderAscBy, req.UserIds, req.BySearch, req.Query)
		if err != nil {
			return nil, err
		}
	} else if req.FilterByUser != "" {
		user, err := h.userClient.GetUserByUsername(ctx, &user.GetUserByUsernameRequest{
			Username: req.FilterByUser,
		})
		if err != nil {
			return nil, status.Error(codes.NotFound, "user not found")
		}

		tweets, err = h.tweetRepository.GetTweets(ctx, req.Category, req.CommunityId, req.RepliesTo, cursor, int(req.Limit), &user.User.UserID, req.TweetIds, false, req.OrderDescBy, req.OrderAscBy, req.UserIds, req.BySearch, req.Query)
		if err != nil {
			return nil, err
		}
	} else if req.FilterByBookmark {
		bookmarks, err := h.interactionClient.GetUserBookmarks(ctx, &interaction.GetUserBookmarksRequest{
			UserId: req.UserId,
		})
		if err != nil {
			return nil, err
		}

		tweets, err = h.tweetRepository.GetTweets(ctx, req.Category, req.CommunityId, req.RepliesTo, cursor, int(req.Limit), nil, bookmarks.TweetIds, false, req.OrderDescBy, req.OrderAscBy, req.UserIds, req.BySearch, req.Query)
		if err != nil {
			return nil, err
		}
	} else if req.FilterByLike {
		likes, err := h.interactionClient.GetUserLikes(ctx, &interaction.GetUserLikesRequest{
			UserId: req.UserId,
		})
		if err != nil {
			return nil, err
		}

		tweets, err = h.tweetRepository.GetTweets(ctx, req.Category, req.CommunityId, req.RepliesTo, cursor, int(req.Limit), nil, likes.TweetIds, false, req.OrderDescBy, req.OrderAscBy, req.UserIds, req.BySearch, req.Query)
		if err != nil {
			return nil, err
		}
	} else {
		tweets, err = h.tweetRepository.GetTweets(ctx, req.Category, req.CommunityId, req.RepliesTo, cursor, int(req.Limit), nil, make([]string, 0), false, req.OrderDescBy, req.OrderAscBy, req.UserIds, req.BySearch, req.Query)
	}
	if err != nil {
		return nil, err
	}

	resp := make([]*tweet.Tweet, 0)

	for _, t := range tweets {
		var repliedToTweetResp tweet.Tweet
		if t.Tweet.RepliedTo != nil {
			repliedToTweet, err := h.tweetRepository.GetTweetById(ctx, *t.Tweet.RepliedTo)
			if err != nil {
				return nil, err
			}
			userRepliedReq := &user.GetUserRequest{
				UserID: repliedToTweet.Tweet.UserID.String(),
			}
			u, err := h.userClient.GetUser(ctx, userRepliedReq)
			if err != nil {
				continue
			}

			repliedToTweetResp = tweet.Tweet{
				TweetId:            repliedToTweetResp.TweetId,
				Usernickname:       u.User.Name,
				Username:           u.User.Username,
				UserProfilePicture: u.User.ProfilePicture,
				IsVerified:         u.User.IsVerified,
				RepliedTo:          &tweet.Tweet{},
				Replies:            make([]*tweet.Tweet, 0),
				IsAdvertisement:    false,
				LikeCount:          repliedToTweetResp.LikeCount,
				ReplyCount:         repliedToTweetResp.ReplyCount,
				RetweetCount:       repliedToTweetResp.RetweetCount,
				CreatedAt:          repliedToTweetResp.CreatedAt,
			}

			if repliedToTweet.Tweet.TweetType == "message" {
				repliedToTweetResp.TweetType = &tweet.Tweet_TweetMessage{
					TweetMessage: &tweet.TweetMessage{
						Content: repliedToTweet.TweetMessage.Content,
						Media:   repliedToTweet.TweetMessage.Media,
					},
				}
			} else if repliedToTweet.Tweet.TweetType == "poll" {
				var option3Count *int64
				if repliedToTweet.TweetPoll.Option3Count != nil {
					val := int64(*repliedToTweet.TweetPoll.Option3Count)
					option3Count = &val
				}

				var option4Count *int64
				if repliedToTweet.TweetPoll.Option4Count != nil {
					val := int64(*repliedToTweet.TweetPoll.Option4Count)
					option4Count = &val
				}

				repliedToTweetResp.TweetType = &tweet.Tweet_TweetPoll{
					TweetPoll: &tweet.TweetPoll{
						Content:      repliedToTweet.TweetPoll.Content,
						Participants: *repliedToTweet.TweetPoll.Participants,
						Option1:      repliedToTweet.TweetPoll.Option1,
						Option1Count: int64(repliedToTweet.TweetPoll.Option1Count),
						Option2:      repliedToTweet.TweetPoll.Option2,
						Option2Count: int64(repliedToTweet.TweetPoll.Option2Count),
						Option3:      repliedToTweet.TweetPoll.Option3,
						Option3Count: option3Count,
						Option4:      repliedToTweet.TweetPoll.Option4,
						Option4Count: option4Count,
					},
				}
			}
		}

		userReq := &user.GetUserRequest{
			UserID: t.Tweet.UserID.String(),
		}

		u, err := h.userClient.GetUser(ctx, userReq)
		if err != nil {
			log.Printf("user %v not found", t.Tweet.UserID)
			continue
		}

		var res *tweet.Tweet
		if t.Tweet.TweetType == "message" {
			res = &tweet.Tweet{
				TweetId:            t.Tweet.TweetID.String(),
				Usernickname:       u.User.Name,
				Username:           u.User.Username,
				UserProfilePicture: u.User.ProfilePicture,
				IsVerified:         u.User.IsVerified,
				RepliedTo:          &repliedToTweetResp,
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
				IsVerified:         u.User.IsVerified,
				RepliedTo:          &repliedToTweetResp,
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
			var retweetParticipants string
			var retweetOption1 string
			var retweetOption1C int64
			var retweetOption2 string
			var retweetOption2C int64
			var retweetOption3 *string
			var retweetOption3C *int64
			var retweetOption4 *string
			var retweetOption4C *int64

			var retweetRepliedTo tweet.Tweet

			if repost.Tweet.RepliedTo != nil {
				retweetreplieduuid, err := uuid.Parse(repost.Tweet.RepliedTo.String())
				if err != nil {
					return nil, err
				}
				retweetRepliedToEntity, err := h.tweetRepository.GetTweetById(ctx, retweetreplieduuid)
				if err != nil {
					return nil, err
				}

				userRetweetReplyReq := &user.GetUserRequest{
					UserID: retweetRepliedToEntity.Tweet.UserID.String(),
				}
				userRetweetReply, err := h.userClient.GetUser(ctx, userRetweetReplyReq)
				if err != nil {
					return nil, err
				}
				retweetRepliedTo = tweet.Tweet{
					TweetId:            retweetRepliedToEntity.Tweet.TweetID.String(),
					Usernickname:       userRetweetReply.User.Name,
					Username:           userRetweetReply.User.Username,
					UserProfilePicture: userRetweetReply.User.ProfilePicture,
					IsVerified:         userRetweetReply.User.IsVerified,
					RepliedTo:          &tweet.Tweet{},
					Replies:            make([]*tweet.Tweet, 0),
					IsAdvertisement:    false,
					LikeCount:          int64(retweetRepliedToEntity.Tweet.LikesCount),
					ReplyCount:         int64(retweetRepliedToEntity.Tweet.RepliesCount),
					RetweetCount:       int64(retweetRepliedToEntity.Tweet.RetweetCount),
					CreatedAt:          timestamppb.New(retweetRepliedToEntity.Tweet.CreatedAt),
				}

				if retweetRepliedToEntity.Tweet.TweetType == "message" {
					retweetRepliedTo.TweetType = &tweet.Tweet_TweetMessage{
						TweetMessage: &tweet.TweetMessage{
							Content: retweetRepliedToEntity.TweetMessage.Content,
							Media:   retweetRepliedToEntity.TweetMessage.Media,
						},
					}
				} else if retweetRepliedToEntity.Tweet.TweetType == "poll" {
					var option3Count *int64
					if retweetRepliedToEntity.TweetPoll.Option3Count != nil {
						val := int64(*retweetRepliedToEntity.TweetPoll.Option3Count)
						option3Count = &val
					}

					var option4Count *int64
					if retweetRepliedToEntity.TweetPoll.Option4Count != nil {
						val := int64(*retweetRepliedToEntity.TweetPoll.Option4Count)
						option4Count = &val
					}

					retweetRepliedTo.TweetType = &tweet.Tweet_TweetPoll{
						TweetPoll: &tweet.TweetPoll{
							Content:      retweetRepliedToEntity.TweetPoll.Content,
							Participants: *retweetRepliedToEntity.TweetPoll.Participants,
							Option1:      retweetRepliedToEntity.TweetPoll.Option1,
							Option1Count: int64(retweetRepliedToEntity.TweetPoll.Option1Count),
							Option2:      retweetRepliedToEntity.TweetPoll.Option2,
							Option2Count: int64(retweetRepliedToEntity.TweetPoll.Option2Count),
							Option3:      retweetRepliedToEntity.TweetPoll.Option3,
							Option3Count: option3Count,
							Option4:      retweetRepliedToEntity.TweetPoll.Option4,
							Option4Count: option4Count,
						},
					}
				}
			}

			if repost.Tweet.TweetType == "message" {
				retweetContent = repost.TweetMessage.Content
				retweetMedia = repost.TweetMessage.Media
				res = &tweet.Tweet{
					TweetId:            t.Tweet.TweetID.String(),
					Usernickname:       u.User.Name,
					Username:           u.User.Username,
					UserProfilePicture: u.User.ProfilePicture,
					IsVerified:         u.User.IsVerified,
					RepliedTo:          &retweetRepliedTo,
					TweetType: &tweet.Tweet_Retweet{
						Retweet: &tweet.Retweet{
							RepostedTweetId:              t.Retweet.RepostedTweet.String(),
							RepostedTweetUsernickname:    userRepost.User.Username,
							RepostedTweetUsername:        userRepost.User.Username,
							RepostedTweetProfilePicture:  userRepost.User.ProfilePicture,
							RepostedTweetIsVerified:      userRepost.User.IsVerified,
							RepostedTweetIsAdvertisement: repost.Tweet.IsAdvertisement,
							RepostedTweetType:            "message",
							RepliedTo:                    &tweet.Tweet{},
							RepostedTweetContent:         retweetContent,
							RepostedTweetMedia:           retweetMedia,
							RepostedTweetLikes:           int64(repost.Tweet.LikesCount),
							RepostedTweetComments:        int64(repost.Tweet.RepliesCount),
							RepostedTweetReposts:         int64(repost.Tweet.RetweetCount),
							UserReposted:                 req.UserId == t.Tweet.UserID.String(),
							RepostedTweetCreatedAt:       timestamppb.New(repost.Tweet.CreatedAt),
						},
					},
					Replies:         make([]*tweet.Tweet, 0),
					IsAdvertisement: t.Tweet.IsAdvertisement,
					LikeCount:       int64(t.Tweet.LikesCount),
					ReplyCount:      int64(t.Tweet.RepliesCount),
					RetweetCount:    int64(t.Tweet.RetweetCount),
					CreatedAt:       timestamppb.New(t.Tweet.CreatedAt),
				}
			} else if repost.Tweet.TweetType == "poll" {
				retweetContent = repost.TweetPoll.Content
				retweetParticipants = *repost.TweetPoll.Participants
				retweetOption1 = repost.TweetPoll.Option1
				retweetOption1C = int64(repost.TweetPoll.Option1Count)
				retweetOption2 = repost.TweetPoll.Option2
				retweetOption2C = int64(repost.TweetPoll.Option2Count)
				retweetOption3 = repost.TweetPoll.Option3
				if repost.TweetPoll.Option3 != nil {
					val := int64(*t.TweetPoll.Option3Count)
					retweetOption3C = &val
				}
				retweetOption4 = repost.TweetPoll.Option4
				if repost.TweetPoll.Option4Count != nil {
					val := int64(*t.TweetPoll.Option4Count)
					retweetOption4C = &val
				}

				res = &tweet.Tweet{
					TweetId:      t.Tweet.TweetID.String(),
					Usernickname: u.User.Name,
					Username:     u.User.Username, UserProfilePicture: u.User.ProfilePicture,
					IsVerified: u.User.IsVerified,
					RepliedTo:  &repliedToTweetResp,
					TweetType: &tweet.Tweet_Retweet{
						Retweet: &tweet.Retweet{
							RepostedTweetId:              t.Retweet.RepostedTweet.String(),
							RepostedTweetUsernickname:    userRepost.User.Username,
							RepostedTweetUsername:        userRepost.User.Username,
							RepostedTweetProfilePicture:  userRepost.User.ProfilePicture,
							RepostedTweetIsVerified:      userRepost.User.IsVerified,
							RepostedTweetIsAdvertisement: repost.Tweet.IsAdvertisement,
							RepostedTweetType:            "poll",
							RepostedTweetContent:         retweetContent,
							RepostedTweetLikes:           int64(repost.Tweet.LikesCount),
							RepostedTweetComments:        int64(repost.Tweet.RepliesCount),
							RepostedTweetReposts:         int64(repost.Tweet.RetweetCount),
							UserReposted:                 req.UserId == t.Tweet.UserID.String(),
							RepostedTweetCreatedAt:       timestamppb.New(repost.Tweet.CreatedAt),
							RepostedTweetparticipants:    retweetParticipants,
							RepostedTweetoption1:         retweetOption1,
							RepostedTweetoption1Count:    retweetOption1C,
							RepostedTweetoption2:         retweetOption2,
							RepostedTweetoption2Count:    retweetOption2C,
							RepostedTweetoption3:         retweetOption3,
							RepostedTweetoption3Count:    retweetOption3C,
							RepostedTweetoption4:         retweetOption4,
							RepostedTweetoption4Count:    retweetOption4C,
						},
					},
					Replies:         make([]*tweet.Tweet, 0),
					IsAdvertisement: t.Tweet.IsAdvertisement,
					LikeCount:       int64(t.Tweet.LikesCount),
					ReplyCount:      int64(t.Tweet.RepliesCount),
					RetweetCount:    int64(t.Tweet.RetweetCount),
					CreatedAt:       timestamppb.New(t.Tweet.CreatedAt),
				}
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

	tw := entities.Tweet{
		TweetID:         tweetId,
		UserID:          userId,
		Category:        req.Category,
		IsAdvertisement: req.IsAdvertisement,
		Community:       req.Community,
		LikesCount:      0,
		RepliesCount:    0,
		RetweetCount:    0,
	}

	if req.RepliedTo != nil && *req.RepliedTo != "" {
		parse, err := uuid.Parse(*req.RepliedTo)
		if err != nil {
			return nil, err
		}

		tw.RepliedTo = &parse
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

	if len(req.Hashtags) > 0 {
		seen := make(map[string]bool)

		for _, ht := range req.Hashtags {
			if _, exist := seen[ht]; !exist {
				seen[ht] = true
				err := h.tweetRepository.UpdateOrCreateHashtags(ctx, ht, tweetId)
				if err != nil {
					return &tweet.CreateTweetResponse{}, err
				}
			}
		}
	}

	return &tweet.CreateTweetResponse{
		Status: true,
	}, nil
}

func (h *TweetGRPCHandler) GetTweetByID(ctx context.Context, req *tweet.GetTweetByIDRequest) (*tweet.GetTweetByIDResponse, error) {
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

	var repliedToTweetResp tweet.Tweet
	if t.Tweet.RepliedTo != nil {
		repliedToTweet, err := h.tweetRepository.GetTweetById(ctx, *t.Tweet.RepliedTo)
		if err != nil {
			return nil, err
		}

		userRepliedReq := &user.GetUserRequest{
			UserID: repliedToTweet.Tweet.UserID.String(),
		}
		u, err := h.userClient.GetUser(ctx, userRepliedReq)
		if err != nil {
			return nil, err
		}

		repliedToTweetResp = tweet.Tweet{
			TweetId:            repliedToTweetResp.TweetId,
			Usernickname:       u.User.Name,
			Username:           u.User.Username,
			UserProfilePicture: u.User.ProfilePicture,
			IsVerified:         u.User.IsVerified,
			RepliedTo:          &tweet.Tweet{},
			Replies:            make([]*tweet.Tweet, 0),
			IsAdvertisement:    false,
			LikeCount:          repliedToTweetResp.LikeCount,
			ReplyCount:         repliedToTweetResp.ReplyCount,
			RetweetCount:       repliedToTweetResp.RetweetCount,
			CreatedAt:          repliedToTweetResp.CreatedAt,
		}

		if repliedToTweet.Tweet.TweetType == "message" {
			repliedToTweetResp.TweetType = &tweet.Tweet_TweetMessage{
				TweetMessage: &tweet.TweetMessage{
					Content: repliedToTweet.TweetMessage.Content,
					Media:   repliedToTweet.TweetMessage.Media,
				},
			}
		} else if repliedToTweet.Tweet.TweetType == "poll" {
			var option3Count *int64
			if repliedToTweet.TweetPoll.Option3Count != nil {
				val := int64(*repliedToTweet.TweetPoll.Option3Count)
				option3Count = &val
			}

			var option4Count *int64
			if repliedToTweet.TweetPoll.Option4Count != nil {
				val := int64(*repliedToTweet.TweetPoll.Option4Count)
				option4Count = &val
			}

			repliedToTweetResp.TweetType = &tweet.Tweet_TweetPoll{
				TweetPoll: &tweet.TweetPoll{
					Content:      repliedToTweet.TweetPoll.Content,
					Participants: *repliedToTweet.TweetPoll.Participants,
					Option1:      repliedToTweet.TweetPoll.Option1,
					Option1Count: int64(repliedToTweet.TweetPoll.Option1Count),
					Option2:      repliedToTweet.TweetPoll.Option2,
					Option2Count: int64(repliedToTweet.TweetPoll.Option2Count),
					Option3:      repliedToTweet.TweetPoll.Option3,
					Option3Count: option3Count,
					Option4:      repliedToTweet.TweetPoll.Option4,
					Option4Count: option4Count,
				},
			}
		}
	}

	var res *tweet.Tweet
	if t.Tweet.TweetType == "message" {
		res = &tweet.Tweet{
			TweetId:            t.Tweet.TweetID.String(),
			Usernickname:       u.User.Name,
			Username:           u.User.Username,
			UserProfilePicture: u.User.ProfilePicture,
			IsVerified:         u.User.IsVerified,
			RepliedTo:          &repliedToTweetResp,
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
			IsVerified:         u.User.IsVerified,
			RepliedTo:          &repliedToTweetResp,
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
				IsVerified:         userRepost.User.IsVerified,
				RepliedTo:          &repliedToTweetResp,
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
				IsVerified:         userRepost.User.IsVerified,
				RepliedTo:          &repliedToTweetResp,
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

func (h *TweetGRPCHandler) LikeTweet(ctx context.Context, req *tweet.TweetLikeTweetRequest) (*tweet.TweetLikeTweetResponse, error) {
	tweetId, err := uuid.Parse(req.TweetId)
	if err != nil {
		return nil, err
	}

	likeReq := &interaction.LikeTweetRequest{
		UserId:  req.UserId,
		TweetId: req.TweetId,
	}

	likeResp, err := h.interactionClient.LikeTweet(ctx, likeReq)
	if err != nil {
		return nil, err
	}

	if likeResp.Liked {
		err = h.tweetRepository.LikeTweet(ctx, tweetId)
		if err != nil {
			return nil, err
		}
	} else {
		err = h.tweetRepository.UnlikeTweet(ctx, tweetId)
		if err != nil {
			return nil, err
		}
	}

	tw, err := h.tweetRepository.GetTweetById(ctx, tweetId)
	if err != nil {
		return nil, err
	}

	return &tweet.TweetLikeTweetResponse{
		Status:    true,
		LikeCount: int64(tw.Tweet.LikesCount),
	}, nil
}

func (h *TweetGRPCHandler) BookmarkTweet(ctx context.Context, req *tweet.TweetBookmarkTweetRequest) (*tweet.TweetBookmarkTweetResponse, error) {
	bookmarkReq := &interaction.BookmarkTweetRequest{
		UserId:  req.UserId,
		TweetId: req.TweetId,
	}

	bookmarkResp, err := h.interactionClient.BookmarkTweet(ctx, bookmarkReq)
	if err != nil {
		return nil, err
	}

	return &tweet.TweetBookmarkTweetResponse{
		Status: bookmarkResp.Status,
	}, nil
}

func (h *TweetGRPCHandler) CreateCommunityCategory(ctx context.Context, req *tweet.CreateTweetCategoryRequest) (*tweet.CreateTweetCategoryResponse, error) {
	cat := entities.TweetCategory{
		CategoryName: req.CategoryName,
	}

	err := h.tweetRepository.CreateTweetCategory(ctx, cat)
	if err != nil {
		return &tweet.CreateTweetCategoryResponse{}, err
	}

	return &tweet.CreateTweetCategoryResponse{
		Status: true,
	}, nil
}

func (h *TweetGRPCHandler) UpdateTweetCategory(ctx context.Context, req *tweet.UpdateTweetCategoryRequest) (*tweet.UpdateTweetCategoryResponse, error) {
	err := h.tweetRepository.UpdateTweetCategory(ctx, int(req.CategoryId), req.CategoryName)
	if err != nil {
		return &tweet.UpdateTweetCategoryResponse{}, err
	}

	return &tweet.UpdateTweetCategoryResponse{
		Status: true,
	}, nil
}

func (h *TweetGRPCHandler) DeleteTweetCategory(ctx context.Context, req *tweet.DeleteTweetCategoryRequest) (*tweet.DeleteTweetCategoryResponse, error) {
	err := h.tweetRepository.DeleteTweetCategory(ctx, int(req.CategoryId))
	if err != nil {
		return &tweet.DeleteTweetCategoryResponse{}, err
	}

	return &tweet.DeleteTweetCategoryResponse{
		Status: true,
	}, nil
}

func (h *TweetGRPCHandler) DeleteTweet(ctx context.Context, req *tweet.DeleteTweetRequest) (*tweet.DeleteTweetResponse, error) {
	tweetId, err := uuid.Parse(req.TweetId)
	if err != nil {
		return &tweet.DeleteTweetResponse{Status: false}, status.Error(codes.InvalidArgument, "invalid tweet ID")
	}

	userId, err := uuid.Parse(req.UserId)
	if err != nil {
		return &tweet.DeleteTweetResponse{Status: false}, status.Error(codes.InvalidArgument, "invalid user ID")
	}

	err = h.tweetRepository.DeleteTweet(ctx, tweetId, userId)
	if err != nil {
		return &tweet.DeleteTweetResponse{Status: false}, err
	}

	return &tweet.DeleteTweetResponse{
		Status: true,
	}, nil
}

func (h *TweetGRPCHandler) GetTweetCategory(ctx context.Context, req *tweet.GetTweetCategoryRequest) (*tweet.GetTweetCategoryResponse, error) {
	cc, err := h.tweetRepository.GetAllTweetCategory(ctx)
	if err != nil {
		return &tweet.GetTweetCategoryResponse{}, err
	}

	resp := make([]*tweet.TweetCategory, 0)

	for _, cat := range cc {
		resp = append(resp, &tweet.TweetCategory{
			CategoryId:   int64(cat.CategoryId),
			CategoryName: cat.CategoryName,
		})
	}

	return &tweet.GetTweetCategoryResponse{
		Status:     true,
		Categories: resp,
	}, nil
}

func (h *TweetGRPCHandler) GetTweetByHashtag(ctx context.Context, req *tweet.GetTweetByHashtagRequest) (*tweet.GetTweetByHashtagResponse, error) {
	ht, err := h.tweetRepository.GetTweetsByHashtag(ctx, req.Hashtag)
	if err != nil {
		return &tweet.GetTweetByHashtagResponse{}, err
	}

	hts := make([]string, 0)

	for _, h := range ht {
		hts = append(hts, h.TweetId.String())
	}

	return &tweet.GetTweetByHashtagResponse{
		TweetIds: hts,
	}, nil
}

func (h *TweetGRPCHandler) GetHashtags(ctx context.Context, req *tweet.GetHashtagsRequest) (*tweet.GetHashtagsResponse, error) {
	ht, err := h.tweetRepository.GetHashtags(ctx, int(req.Limit), req.OrderDescBy)
	if err != nil {
		return &tweet.GetHashtagsResponse{}, err
	}

	hth := make([]*tweet.Hashtag, 0)

	for _, h := range ht {
		hth = append(hth, &tweet.Hashtag{
			Hashtag:    h.Hashtag,
			TweetCount: int64(h.TweetCount),
		})
	}

	return &tweet.GetHashtagsResponse{
		Hashtags: hth,
	}, nil
}
