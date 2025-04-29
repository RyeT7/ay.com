package controller

import (
	"context"

	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	"github.com/RyeT7/WEB-RU-242/pb/auth"
	"github.com/RyeT7/WEB-RU-242/pb/user"
	"google.golang.org/grpc"
)

type AuthGRPCHandler struct {
	userClient *config.UserServiceClient
	auth.UnimplementedAuthServiceServer
}

func NewAuthGRPCHandler(grpc *grpc.Server, userClient *config.UserServiceClient) {
	gRPCHandler := &AuthGRPCHandler{
		userClient: userClient,
	}

	auth.RegisterAuthServiceServer(grpc, gRPCHandler)
}

func (c *AuthGRPCHandler) RegisterUser(ctx context.Context, req *auth.RegisterUserRequest) (*auth.RegisterUserResponse, error) {
	createUserReq := &user.CreateUserRequest{
		Name:           req.Name,
		Username:       req.Username,
		Email:          req.Email,
		Password:       req.Password,
		Gender:         req.Gender,
		ProfilePicture: req.ProfilePicture,
		Banner:         req.Banner,
		Dob:            req.Dob,
	}

	uresp, err := c.userClient.CreateUser(ctx, createUserReq)
	if err != nil {
		return nil, err
	}

	resp := &auth.RegisterUserResponse{
		Status: uresp.Status,
	}

	return resp, nil
}

func (c *AuthGRPCHandler) LoginUser(ctx context.Context, req *auth.LoginUserRequest) (*auth.LoginUserResponse, error) {
	getUserByEmailReq := &user.GetUserByEmailRequest{
		Email: req.Email,
	}

	uresp, err := c.userClient.GetUserByEmail(ctx, getUserByEmailReq)
	if err != nil {
		return nil, err
	}

	resp := &auth.LoginUserResponse{
		Status: uresp.Status,
		User: &auth.AuthUser{
			UserID:         uresp.User.UserID,
			Name:           uresp.User.Name,
			Username:       uresp.User.UserID,
			Email:          uresp.User.Email,
			Password:       uresp.User.Password,
			Gender:         uresp.User.Gender,
			ProfilePicture: uresp.User.ProfilePicture,
			Banner:         uresp.User.Banner,
			Dob:            uresp.User.Dob,
		},
	}

	return resp, nil
}
