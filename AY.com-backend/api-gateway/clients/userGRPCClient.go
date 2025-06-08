package clients

import (
	"context"
	"time"

	"github.com/RyeT7/WEB-RU-242/pb/user"
	"github.com/RyeT7/WEB-RU-242/util"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UserServiceClient struct {
	client user.UserServiceClient
	conn   *grpc.ClientConn
}

func NewUserServiceClient() (*UserServiceClient, error) {
	userServiceAddr, err := util.Getenv("USER_SERVICE_ADDR")
	if err != nil {
		return nil, err
	}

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

func (c *UserServiceClient) CreateUser(ctx context.Context, req *user.CreateUserRequest) (*user.CreateUserResponse, error) {
	return c.client.CreateUser(ctx, req)
}

func (c *UserServiceClient) GetUser(ctx context.Context, req *user.GetUserRequest) (*user.GetUserResponse, error) {
	return c.client.GetUser(ctx, req)
}

func (c *UserServiceClient) CheckEmail(ctx context.Context, req *user.CheckEmailRequest) (*user.CheckEmailResponse, error) {
	return c.client.CheckEmail(ctx, req)
}

func (c *UserServiceClient) CheckUsername(ctx context.Context, req *user.CheckUsernameRequest) (*user.CheckUsernameResponse, error) {
	return c.client.CheckUsername(ctx, req)
}

func (c *UserServiceClient) GetSecurityQuestions(ctx context.Context, req *user.Empty) (*user.GetSecurityQuestionsResponse, error) {
	return c.client.GetSecurityQuestions(ctx, req)
}

func (c *UserServiceClient) UpdateGoogleUser(ctx context.Context, req *user.UpdateUserGoogleRequest) (*user.UpdateUserGoogleResponse, error) {
	return c.client.UpdateUserGoogle(ctx, req)
}

func (c *UserServiceClient) GetUserProfile(ctx context.Context, req *user.GetUserProfileRequest) (*user.GetUserProfileResponse, error) {
	return c.client.GetUserProfile(ctx, req)
}

func (c *UserServiceClient) GetAllUserProfiles(ctx context.Context, req *user.GetAllUserProfilesRequest) (*user.GetAllUserProfilesResponse, error) {
	return c.client.GetAllUserProfiles(ctx, req)
}

func (c *UserServiceClient) FollowUser(ctx context.Context, req *user.UserFollowUserRequest) (*user.UserFollowUserResponse, error) {
	return c.client.FollowUser(ctx, req)
}

func (c *UserServiceClient) GetUserByUsername(ctx context.Context, req *user.GetUserByUsernameRequest) (*user.GetUserByUsernameResponse, error) {
	return c.client.GetUserByUsername(ctx, req)
}
