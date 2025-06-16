package handler

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/RyeT7/WEB-RU-242/clients"
	"github.com/RyeT7/WEB-RU-242/entities"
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
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.RetweetRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	reqP := &tweet.RetweetRequest{
		TweetId: req.TweetId,
		UserId:  userId.(string),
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
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var tweetReq entities.GetTweetsRequest

	err := c.ShouldBindJSON(&tweetReq)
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
		UserId:           userId.(string),
		FilterByUser:     tweetReq.FilterByUser,
		FilterByBookmark: tweetReq.FilterByBookmark,
		FilterByLike:     tweetReq.FilterByLike,
		MediaOnly:        tweetReq.MediaOnly,
		OrderDescBy:      tweetReq.OrderDescBy,
		OrderAscBy:       tweetReq.OrderAscBy,
		BySearch:         tweetReq.BySearch,
		Query:            tweetReq.Query,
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
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var tweetReq entities.CreateTweetRequest

	err := c.ShouldBindJSON(&tweetReq)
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
			UserId: userId.(string),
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
			Hashtags:        tweetReq.Hashtags,
		}
	} else if tweetReq.Poll != nil {
		reqP = &tweet.CreateTweetRequest{
			UserId: userId.(string),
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
			Hashtags: tweetReq.Hashtags,
		}
	} else if tweetReq.Retweet != nil {
		reqP = &tweet.CreateTweetRequest{
			UserId: userId.(string),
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

	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	reqP := &tweet.TweetLikeTweetRequest{
		TweetId: tweetReq.TweetID,
		UserId:  userId.(string),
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

	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	reqP := &tweet.TweetBookmarkTweetRequest{
		TweetId: tweetReq.TweetID,
		UserId:  userId.(string),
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

// DeleteTweet godoc
// @Summary Delete a tweet
// @Description Delete a tweet if the user owns it or if it's a reply to their tweet
// @Tags tweet
// @Accept json
// @Produce json
// @Param request body entities.DeleteTweetRequest true "Delete tweet request"
// @Success 200 {object} map[string]interface{} "Success response"
// @Failure 400 {object} map[string]interface{} "Bad request - data incomplete"
// @Failure 401 {object} map[string]interface{} "Unauthorized - user not found"
// @Failure 403 {object} map[string]interface{} "Forbidden - permission denied"
// @Failure 500 {object} map[string]interface{} "Internal server error - tweet service failure"
// @Security BearerAuth
// @Router /api/tweet/delete-tweet [delete]
func (h *TweetHandler) DeleteTweet(c *gin.Context) {
	var tweetReq entities.DeleteTweetRequest

	err := c.ShouldBindJSON(&tweetReq)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "data incomplete"})
		return
	}

	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	reqP := &tweet.DeleteTweetRequest{
		TweetId: tweetReq.TweetID,
		UserId:  userId.(string),
	}

	resp, err := h.client.DeleteTweet(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tweet service failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": resp.Status,
	})
}

// GetHashtags godoc
// @Summary Get trending hashtags
// @Description Get a list of trending hashtags with optional ordering and limit
// @Tags tweet
// @Accept json
// @Produce json
// @Param request body entities.GetHashtags true "Get hashtags request"
// @Success 200 {object} map[string]interface{} "Success response with hashtags data"
// @Failure 400 {object} map[string]interface{} "Bad request - data incomplete"
// @Failure 500 {object} map[string]interface{} "Internal server error - tweet service failure"
// @Security BearerAuth
// @Router /api/tweet/get-hashtags [post]
func (h *TweetHandler) GetHashtags(c *gin.Context) {
	var req entities.GetHashtags

	err := c.ShouldBindJSON(&req)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "data incomplete"})
		return
	}

	reqP := &tweet.GetHashtagsRequest{
		Limit:       int64(req.Limit),
		OrderDescBy: req.OrderDescBy,
	}

	resp, err := h.client.GetHashtags(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tweet service failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}
