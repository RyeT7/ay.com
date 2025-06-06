package main

import (
	"fmt"
	"log"
	"net"

	"github.com/RyeT7/WEB-RU-242/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/internal/database"
	"github.com/RyeT7/WEB-RU-242/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/internal/util"
	"google.golang.org/grpc"
)

func main() {
	red, err := controller.NewUserRedisController()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.InitDB()
	if err != nil {
		log.Fatal(err)
	}
	userRepository := repository.NewUserRepository(db, red.Client)

	mediaClient, err := services.NewMediaServiceClient()
	if err != nil {
		log.Panic(err)
	}

	interactionClient, err := services.NewInteractionServiceClient()
	if err != nil {
		log.Panic(err)
	}

	grpcPort, err := util.Getenv("GRPC_PORT")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatal(err)
	}

	controller.NewUserGRPCHandler(grpcServer, *userRepository, *mediaClient, *interactionClient)

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
