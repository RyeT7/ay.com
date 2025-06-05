package services

import (
	"context"
	"os"
	"time"

	user "github.com/RyeT7/WEB-RU-242/tweet-service/pb/users"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UserServiceClient struct {
	client user.UserServiceClient
	conn   *grpc.ClientConn
}

func NewUserServiceClient() (*UserServiceClient, error) {
	userServiceAddr := os.Getenv("USER_SERVICE_ADDR")

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(userServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := user.NewUserServiceClient(conn)

	return &UserServiceClient{
		client: client,
		conn:   conn,
	}, nil
}

func (c *UserServiceClient) GetUser(ctx context.Context, req *user.GetUserRequest) (*user.GetUserResponse, error) {
	return c.client.GetUser(ctx, req)
}

func (c *UserServiceClient) GetUserByUsername(ctx context.Context, req *user.GetUserByUsernameRequest) (*user.GetUserByUsernameResponse, error) {
	return c.client.GetUserByUsername(ctx, req)
}
