package main

import (
	"fmt"
	"log"
	"net"

	"github.com/RyeT7/WEB-RU-242/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	"google.golang.org/grpc"
)

func main() {
	client, err := services.NewUserServiceClient()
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

	controller.NewAuthGRPCHandler(grpcServer, client)

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
