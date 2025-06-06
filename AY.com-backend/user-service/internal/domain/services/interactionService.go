package services

import (
	"context"
	"os"
	"time"

	"github.com/RyeT7/WEB-RU-242/pb/interaction"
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

func (c *InteractionServiceClient) FollowUser(ctx context.Context, req *interaction.FollowUserRequest) (*interaction.FollowUserResponse, error) {
	return c.client.FollowUser(ctx, req)
}
