package controller

import (
	"context"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/pb"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type UserGRPCHandler struct {
	userRepository repository.UserRepository
	pb.UnimplementedUserServiceServer
}

func NewUserGRPCHandler(grpc *grpc.Server, userRepository repository.UserRepository) {
	gRPCHandler := &UserGRPCHandler{
		userRepository: userRepository,
	}

	pb.RegisterUserServiceServer(grpc, gRPCHandler)
}

func (c *UserGRPCHandler) GetUserById(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	userId, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, err
	}

	user, err := c.userRepository.GetUserById(userId)

	if err == gorm.ErrRecordNotFound {
		return &pb.GetUserResponse{
			Status: false,
			User:   &pb.User{},
		}, nil
	}

	return &pb.GetUserResponse{
		Status: true,
		User: &pb.User{
			UserID:         user.UserID.String(),
			Name:           user.Name,
			Username:       user.Username,
			Email:          user.Email,
			Password:       user.Password,
			Gender:         user.Gender,
			ProfilePicture: user.ProfilePicture,
			Banner:         user.Banner,
			Dob:            timestamppb.New(user.Dob),
		},
	}, nil
}

func (c *UserGRPCHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	user := entities.User{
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

	err := c.userRepository.CreateUser(user)
	if err != nil {
		return &pb.CreateUserResponse{Status: false}, err
	}

	return &pb.CreateUserResponse{Status: true}, nil
}
