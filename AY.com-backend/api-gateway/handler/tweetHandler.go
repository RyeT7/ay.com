package handler

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/RyeT7/WEB-RU-242/clients"
	"github.com/RyeT7/WEB-RU-242/entities"
	"github.com/RyeT7/WEB-RU-242/pb/auth"
	"github.com/RyeT7/WEB-RU-242/pb/tweet"
	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type TweetHandler struct {
	client     *clients.TweetServiceClient
	authClient *clients.AuthServiceClient
}

func NewTweetHandler(client *clients.TweetServiceClient, authClient *clients.AuthServiceClient) TweetHandler {
	return TweetHandler{
		client:     client,
		authClient: authClient,
	}
}

func (h *TweetHandler) Retweet(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
		return
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
		return
	}

	reqAcc := &auth.AccessTokenToUserIdRequest{
		AccessToken: parts[1],
	}

	respAcc, err := h.authClient.AccessTokenToUserId(context.Background(), reqAcc)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user id not retrieved"})
		return
	}

	var req entities.RetweetRequest

	err = c.ShouldBindJSON(&req)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	reqP := &tweet.RetweetRequest{
		TweetId: req.TweetId,
		UserId:  respAcc.UserId,
	}

	resp, err := h.client.Retweet(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tweet service failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *TweetHandler) GetTweets(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
		return
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
		return
	}

	reqAcc := &auth.AccessTokenToUserIdRequest{
		AccessToken: parts[1],
	}

	respAcc, err := h.authClient.AccessTokenToUserId(context.Background(), reqAcc)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user id not retrieved"})
		return
	}

	var tweetReq entities.GetTweetsRequest

	err = c.ShouldBindJSON(&tweetReq)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "data incomplete"})
		return
	}

	var cursor *timestamppb.Timestamp
	if tweetReq.Cursor != nil && *tweetReq.Cursor != "" {
		parsedTime, err := time.Parse(time.RFC3339, *tweetReq.Cursor)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "time can not be parsed"})
			return
		}
		cursor = timestamppb.New(parsedTime)
	}

	community := ""
	if tweetReq.Community != nil {
		community = *tweetReq.Community
	}

	repliesTo := ""
	if tweetReq.RepliesTo != nil {
		repliesTo = *tweetReq.RepliesTo
	}

	limit := int64(10)
	if tweetReq.Limit > 0 {
		limit = int64(tweetReq.Limit)
	}

	reqP := &tweet.GetTweetsRequest{
		Category:         tweetReq.Category,
		CommunityId:      community,
		RepliesTo:        &repliesTo,
		Cursor:           cursor,
		Limit:            limit,
		UserId:           respAcc.UserId,
		FilterByUser:     tweetReq.FilterByUser,
		FilterByBookmark: tweetReq.FilterByBookmark,
		FilterByLike:     tweetReq.FilterByLike,
		MediaOnly:        tweetReq.MediaOnly,
	}

	resp, err := h.client.GetTweets(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tweet service failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":      resp.Status,
		"tweets":      resp.Tweets,
		"next_cursor": resp.NextCursor,
	})
}

func (h *TweetHandler) CreateTweet(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
		return
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		log.Print(authHeader)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
		return
	}

	reqAcc := &auth.AccessTokenToUserIdRequest{
		AccessToken: parts[1],
	}

	respAcc, err := h.authClient.AccessTokenToUserId(context.Background(), reqAcc)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user id not retrieved"})
		return
	}

	var tweetReq entities.CreateTweetRequest

	err = c.ShouldBindJSON(&tweetReq)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid data"})
		return
	}

	if tweetReq.Message == nil && tweetReq.Poll == nil && tweetReq.Retweet == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "data invalid, all parts are null"})
		return
	}

	var reqP *tweet.CreateTweetRequest
	if tweetReq.Message != nil {
		var tweetMedias []*tweet.TweetMedia
		for _, m := range tweetReq.Message.Media {
			tweetMedia := &tweet.TweetMedia{
				Media: m.Media,
				Type:  m.MediaType,
			}

			tweetMedias = append(tweetMedias, tweetMedia)
		}

		reqP = &tweet.CreateTweetRequest{
			UserId: respAcc.UserId,
			TweetType: &tweet.CreateTweetRequest_TweetMessageRequest{
				TweetMessageRequest: &tweet.TweetMessageRequest{
					Content: tweetReq.Message.Content,
					Medias:  tweetMedias,
				},
			},
			RepliedTo:       tweetReq.RepliedTo,
			Category:        tweetReq.Category,
			Community:       tweetReq.Community,
			IsAdvertisement: false,
		}
	} else if tweetReq.Poll != nil {
		reqP = &tweet.CreateTweetRequest{
			UserId: respAcc.UserId,
			TweetType: &tweet.CreateTweetRequest_TweetPollRequest{
				TweetPollRequest: &tweet.TweetPollRequest{
					Content:      tweetReq.Poll.Content,
					Participants: *tweetReq.Poll.Participants,
					Option1:      tweetReq.Poll.Option1,
					Option2:      tweetReq.Poll.Option2,
					Option3:      tweetReq.Poll.Option3,
					Option4:      tweetReq.Poll.Option4,
				},
			},
		}
	} else if tweetReq.Retweet != nil {
		reqP = &tweet.CreateTweetRequest{
			UserId: respAcc.UserId,
			TweetType: &tweet.CreateTweetRequest_RetweetRequest{
				RetweetRequest: &tweet.RetweetRequest{
					TweetId: tweetReq.Retweet.TweetId,
				},
			},
		}
	}

	resp, err := h.client.CreateTweet(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tweet service failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *TweetHandler) GetTweetByID(c *gin.Context) {
	var tweetReq entities.GetTweetByIDRequest

	err := c.ShouldBindJSON(&tweetReq)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "data incomplete"})
		return
	}

	reqP := &tweet.GetTweetByIDRequest{
		TweetId: tweetReq.TweetId,
	}

	resp, err := h.client.GetTweetByID(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tweet service failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": resp.Status,
		"tweet":  resp.Tweet,
	})
}

func (h *TweetHandler) LikeTweet(c *gin.Context) {
	var tweetReq entities.LikeTweetRequest

	err := c.ShouldBindJSON(&tweetReq)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "data incomplete"})
		return
	}

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
		return
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
		return
	}

	reqAcc := &auth.AccessTokenToUserIdRequest{
		AccessToken: parts[1],
	}

	respAcc, err := h.authClient.AccessTokenToUserId(context.Background(), reqAcc)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user id not retrieved"})
		return
	}

	reqP := &tweet.TweetLikeTweetRequest{
		TweetId: tweetReq.TweetID,
		UserId:  respAcc.UserId,
	}

	resp, err := h.client.LikeTweet(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tweet service failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": resp.Status,
		"data":   resp,
	})
}

func (h *TweetHandler) BookmarkTweet(c *gin.Context) {
	var tweetReq entities.LikeTweetRequest

	err := c.ShouldBindJSON(&tweetReq)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "data incomplete"})
		return
	}

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
		return
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
		return
	}

	reqAcc := &auth.AccessTokenToUserIdRequest{
		AccessToken: parts[1],
	}

	respAcc, err := h.authClient.AccessTokenToUserId(context.Background(), reqAcc)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user id not retrieved"})
		return
	}

	reqP := &tweet.TweetBookmarkTweetRequest{
		TweetId: tweetReq.TweetID,
		UserId:  respAcc.UserId,
	}

	resp, err := h.client.BookmarkTweet(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tweet service failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": resp.Status,
		"data":   resp,
	})
}
