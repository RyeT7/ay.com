package clients

import (
	"context"
	"time"

	"github.com/RyeT7/WEB-RU-242/pb/auth"
	"github.com/RyeT7/WEB-RU-242/util"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type AuthServiceClient struct {
	client auth.AuthServiceClient
	conn   *grpc.ClientConn
}

func NewAuthServiceClient() (*AuthServiceClient, error) {
	authServiceAddr, err := util.Getenv("AUTH_SERVICE_ADDR")
	if err != nil {
		return nil, err
	}

	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(authServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := auth.NewAuthServiceClient(conn)

	return &AuthServiceClient{
		client: client,
		conn:   conn,
	}, nil
}

func (c *AuthServiceClient) RegisterUser(ctx context.Context, req *auth.RegisterUserRequest) (*auth.RegisterUserResponse, error) {
	return c.client.RegisterUser(ctx, req)
}

func (c *AuthServiceClient) LoginUser(ctx context.Context, req *auth.LoginUserRequest) (*auth.LoginUserResponse, error) {
	return c.client.LoginUser(ctx, req)
}

func (c *AuthServiceClient) SendOTP(ctx context.Context, req *auth.SendOTPRequest) (*auth.SendOTPResponse, error) {
	return c.client.SendOTP(ctx, req)
}

func (c *AuthServiceClient) GoogleSignIn(ctx context.Context, req *auth.GoogleSignInRequest) (*auth.GoogleSignInResponse, error) {
	return c.client.GoogleSignIn(ctx, req)
}

func (c *AuthServiceClient) Refresh(ctx context.Context, req *auth.RefreshRequest) (*auth.RefreshResponse, error) {
	return c.client.Refresh(ctx, req)
}

func (c *AuthServiceClient) Logout(ctx context.Context, req *auth.LogoutRequest) (*auth.LogoutResponse, error) {
	return c.client.Logout(ctx, req)
}

func (c *AuthServiceClient) AccessTokenToUserId(ctx context.Context, req *auth.AccessTokenToUserIdRequest) (*auth.AccessTokenToUserIdResponse, error) {
	return c.client.AccessTokenToUserId(ctx, req)
}
