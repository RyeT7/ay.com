package config

import (
	"context"
	"time"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	userpb "github.com/RyeT7/WEB-RU-242/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserServiceClient struct {
	client userpb.UserServiceClient
	conn   *grpc.ClientConn
}

func NewGRPCClient(addr string) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func NewUserServiceClient() (*UserServiceClient, error) {
	userServiceAddr, err := Getenv("USER_SERVICE_ADDR")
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

func (c *UserServiceClient) CreateUser(ctx context.Context, req entities.RegisterRequest) (*userpb.CreateUserResponse, error) {
	createUserReq := &userpb.CreateUserRequest{
		Name:           req.Name,
		Username:       req.Username,
		Email:          req.Email,
		Password:       req.Password,
		Gender:         req.Gender,
		ProfilePicture: req.ProfilePicture,
		Banner:         req.Banner,
		Dob:            timestamppb.New(req.Dob),
	}

	resp, err := c.client.CreateUser(ctx, createUserReq)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
