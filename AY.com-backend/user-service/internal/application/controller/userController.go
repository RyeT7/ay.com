package controller

import (
	"context"

	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/pb"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserGRPCHandler struct {
	userRepository repository.UserRepository
	pb.UnimplementedUserServiceServer
}

func NewGRPCUserService(grpc *grpc.Server, userRepository repository.UserRepository) {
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

	user := c.userRepository.GetUserById(userId)

	if user == nil {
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
			Dob:            &timestamppb.Timestamp{},
		},
	}, nil
}
