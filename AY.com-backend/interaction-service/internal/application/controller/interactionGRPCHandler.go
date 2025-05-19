package controller

import (
	"github.com/RyeT7/WEB-RU-242/interaction-service/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/interaction-service/pb/interaction"
	"google.golang.org/grpc"
)

type InteractionGRPCHandler struct {
	interactionRepository repository.InteractionRepository
	interaction.UnimplementedInteractionServiceServer
}

func NewInteractionGRPCHandler(grpc *grpc.Server, interactionRepository repository.InteractionRepository) {
	gRPCHandler := &InteractionGRPCHandler{
		interactionRepository: interactionRepository,
	}

	interaction.RegisterInteractionServiceServer(grpc, gRPCHandler)
}
