package main

import (
	"fmt"
	"log"
	"net"

	"github.com/RyeT7/WEB-RU-242/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	"google.golang.org/grpc"
)

func main() {
	redis, err := services.NewRedisService()
	if err != nil {
		log.Fatal(err)
	}

	repository := repository.NewAuthRespository(redis.Client)

	userClient, err := services.NewUserServiceClient()
	if err != nil {
		log.Fatal(err)
	}

	emailClient, err := services.NewEmailServiceClient()
	if err != nil {
		log.Fatal(err)
	}

	grpcPort, err := config.Getenv("GRPC_PORT")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatal(err)
	}

	controller.NewAuthGRPCHandler(grpcServer, userClient, emailClient, repository)

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
