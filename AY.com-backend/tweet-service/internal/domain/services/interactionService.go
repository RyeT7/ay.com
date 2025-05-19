package services

import (
	"context"
	"os"
	"time"

	"github.com/RyeT7/WEB-RU-242/tweet-service/pb/interaction"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type InteractionServiceClient struct {
	client interaction.InteractionServiceClient
	conn   *grpc.ClientConn
}

func NewInteractionServiceClient() (*InteractionServiceClient, error) {
	interactionServiceAddr := os.Getenv("INTERACTION_SERVICE_ADDR")

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(interactionServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := interaction.NewInteractionServiceClient(conn)

	return &InteractionServiceClient{
		client: client,
		conn:   conn,
	}, nil
}

func (c *InteractionServiceClient) GetUserLikes(ctx context.Context, req *interaction.GetUserLikesRequest) (*interaction.GetUserLikesResponse, error) {
	return c.client.GetUserLikes(ctx, req)
}

func (c *InteractionServiceClient) GetUserBookmarks(ctx context.Context, req *interaction.GetUserBookmarksRequest) (*interaction.GetUserBookmarksResponse, error) {
	return c.client.GetUserBookmarks(ctx, req)
}

func (c *InteractionServiceClient) LikeTweet(ctx context.Context, req *interaction.LikeTweetRequest) (*interaction.LikeTweetResponse, error) {
	return c.client.LikeTweet(ctx, req)
}

func (c *InteractionServiceClient) BookmarkTweet(ctx context.Context, req *interaction.BookmarkTweetRequest) (*interaction.BookmarkTweetResponse, error) {
	return c.client.BookmarkTweet(ctx, req)
}
