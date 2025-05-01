package controller

import (
	"context"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	user "github.com/RyeT7/WEB-RU-242/pb"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type UserGRPCHandler struct {
	userRepository repository.UserRepository
	user.UnimplementedUserServiceServer
}

func NewUserGRPCHandler(grpc *grpc.Server, userRepository repository.UserRepository) {
	gRPCHandler := &UserGRPCHandler{
		userRepository: userRepository,
	}

	user.RegisterUserServiceServer(grpc, gRPCHandler)
}

func (c *UserGRPCHandler) CreateGoogleUser(ctx context.Context, req *user.CreateGoogleUserRequest) (*user.CreateGoogleUserResponse, error) {
	u := entities.User{
		UserID:         uuid.New(),
		GoogleID:       req.Googleid,
		Name:           req.Name,
		Email:          req.Email,
		Gender:         req.Gender,
		ProfilePicture: req.ProfilePicture,
	}

	err := c.userRepository.CreateUser(u)
	if err != nil {
		return &user.CreateGoogleUserResponse{}, err
	}

	return &user.CreateGoogleUserResponse{
		Status: true,
	}, nil
}

func (c *UserGRPCHandler) GetUser(ctx context.Context, req *user.GetUserRequest) (*user.GetUserResponse, error) {
	userId, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, err
	}

	u, err := c.userRepository.GetUserById(userId)

	if err == gorm.ErrRecordNotFound {
		return &user.GetUserResponse{
			Status: false,
			User:   &user.User{},
		}, nil
	}

	return &user.GetUserResponse{
		Status: true,
		User: &user.User{
			UserID:         u.UserID.String(),
			Name:           u.Name,
			Username:       u.Username,
			Email:          u.Email,
			Password:       u.Password,
			Gender:         u.Gender,
			ProfilePicture: u.ProfilePicture,
			Banner:         u.Banner,
			Dob:            timestamppb.New(u.Dob),
		},
	}, nil
}

func (c *UserGRPCHandler) CreateUser(ctx context.Context, req *user.CreateUserRequest) (*user.CreateUserResponse, error) {
	u := entities.User{
		UserID:         uuid.New(),
		Name:           req.Name,
		Username:       req.Username,
		Email:          req.Email,
		Password:       req.Password,
		Gender:         req.Gender,
		ProfilePicture: "",
		Banner:         "",
		Dob:            req.Dob.AsTime(),
	}

	err := c.userRepository.CreateUser(u)
	if err != nil {
		return &user.CreateUserResponse{Status: false}, err
	}

	return &user.CreateUserResponse{Status: true}, nil
}

func (c *UserGRPCHandler) GetUserByEmail(ctx context.Context, req *user.GetUserByEmailRequest) (*user.GetUserByEmailResponse, error) {
	u, err := c.userRepository.GetUserByEmail(req.Email)
	if err != nil {
		return &user.GetUserByEmailResponse{
			Status: false,
			User:   &user.User{},
		}, err
	}

	return &user.GetUserByEmailResponse{
		Status: true,
		User: &user.User{
			UserID:         u.UserID.String(),
			Name:           u.Name,
			Username:       u.Username,
			Email:          u.Email,
			Password:       u.Password,
			Gender:         u.Gender,
			ProfilePicture: u.ProfilePicture,
			Banner:         u.Banner,
			Dob:            timestamppb.New(u.Dob),
		},
	}, nil
}
