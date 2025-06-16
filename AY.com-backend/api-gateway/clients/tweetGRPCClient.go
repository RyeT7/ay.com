package clients

import (
	"context"
	"time"

	"github.com/RyeT7/WEB-RU-242/pb/tweet"
	"github.com/RyeT7/WEB-RU-242/util"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type TweetServiceClient struct {
	client tweet.TweetServiceClient
	conn   *grpc.ClientConn
}

func NewTweetServiceClient() (*TweetServiceClient, error) {
	tweetServiceAddr, err := util.Getenv("TWEET_SERVICE_ADDR")
	if err != nil {
		return nil, err
	}

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(tweetServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := tweet.NewTweetServiceClient(conn)

	return &TweetServiceClient{
		client: client,
		conn:   conn,
	}, nil
}

func (c *TweetServiceClient) GetTweets(ctx context.Context, req *tweet.GetTweetsRequest) (*tweet.GetTweetsResponse, error) {
	return c.client.GetTweets(ctx, req)
}

func (c *TweetServiceClient) CreateTweet(ctx context.Context, req *tweet.CreateTweetRequest) (*tweet.CreateTweetResponse, error) {
	return c.client.CreateTweet(ctx, req)
}

func (c *TweetServiceClient) Retweet(ctx context.Context, req *tweet.RetweetRequest) (*tweet.RetweetResponse, error) {
	return c.client.Retweet(ctx, req)
}

func (c *TweetServiceClient) GetTweetByID(ctx context.Context, req *tweet.GetTweetByIDRequest) (*tweet.GetTweetByIDResponse, error) {
	return c.client.GetTweetByID(ctx, req)
}

func (c *TweetServiceClient) LikeTweet(ctx context.Context, req *tweet.TweetLikeTweetRequest) (*tweet.TweetLikeTweetResponse, error) {
	return c.client.LikeTweet(ctx, req)
}

func (c *TweetServiceClient) BookmarkTweet(ctx context.Context, req *tweet.TweetBookmarkTweetRequest) (*tweet.TweetBookmarkTweetResponse, error) {
	return c.client.BookmarkTweet(ctx, req)
}

func (c *TweetServiceClient) DeleteTweet(ctx context.Context, req *tweet.DeleteTweetRequest) (*tweet.DeleteTweetResponse, error) {
	return c.client.DeleteTweet(ctx, req)
}

func (c *TweetServiceClient) GetHashtags(ctx context.Context, req *tweet.GetHashtagsRequest) (*tweet.GetHashtagsResponse, error) {
	return c.client.GetHashtags(ctx, req)
}
