package controller

import (
	"context"
	"log"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	userpb "github.com/RyeT7/WEB-RU-242/pb"
)

type AuthGRPCHandler struct {
	userClient *config.UserServiceClient
}

func NewAuthGRPCHandler(userClient *config.UserServiceClient) *AuthGRPCHandler {
	return &AuthGRPCHandler{
		userClient: userClient,
	}
}

func (c *AuthGRPCHandler) RegisterUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
	createUserReq := entities.RegisterRequest{
		Name:           req.Name,
		Username:       req.Username,
		Email:          req.Email,
		Password:       req.Password,
		Gender:         req.Gender,
		ProfilePicture: req.ProfilePicture,
		Banner:         req.Banner,
		Dob:            req.Dob.AsTime(),
	}

	resp, err := c.userClient.CreateUser(ctx, createUserReq)
	if err != nil {
		log.Print(err)
		return nil, err
	}

	return resp, nil
}
