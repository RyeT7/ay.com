package controller

import (
	"github.com/RyeT7/WEB-RU-242/community/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/community/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/community/pb/community"
	"google.golang.org/grpc"
)

type CommunityGRPCHandler struct {
	communityRepository repository.CommunityRepository
	mediaClient         services.MediaServiceClient
	community.UnimplementedCommunityServiceServer
}

func NewCommunityGRPCHandler(grpc *grpc.Server, communityRepository repository.CommunityRepository, media services.MediaServiceClient) {
	gRPCHandler := &CommunityGRPCHandler{
		communityRepository: communityRepository,
		mediaClient:         media,
	}

	community.RegisterCommunityServiceServer(grpc, gRPCHandler)
}
