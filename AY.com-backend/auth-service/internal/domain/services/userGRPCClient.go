package services

import (
	"context"
	"time"

	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	userpb "github.com/RyeT7/WEB-RU-242/pb/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UserServiceClient struct {
	client userpb.UserServiceClient
	conn   *grpc.ClientConn
}

func NewUserServiceClient() (*UserServiceClient, error) {
	userServiceAddr, err := config.Getenv("USER_SERVICE_ADDR")
	if err != nil {
		return nil, err
	}

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(userServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := userpb.NewUserServiceClient(conn)

	return &UserServiceClient{
		client: client,
		conn:   conn,
	}, nil
}

func (c *UserServiceClient) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
	return c.client.CreateUser(ctx, req)
}

func (c *UserServiceClient) GetUserByEmail(ctx context.Context, req *userpb.GetUserByEmailRequest) (*userpb.GetUserByEmailResponse, error) {
	return c.client.GetUserByEmail(ctx, req)
}

func (c *UserServiceClient) CreateGoogleUser(ctx context.Context, req *userpb.CreateGoogleUserRequest) (*userpb.CreateGoogleUserResponse, error) {
	return c.client.CreateGoogleUser(ctx, req)
}

func (c *UserServiceClient) GetUserByGoogleID(ctx context.Context, req *userpb.GetUserByGoogleIDRequest) (*userpb.GetUserByGoogleIDResponse, error) {
	return c.client.GetUserByGoogleID(ctx, req)
}
