package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/RyeT7/WEB-RU-242/interaction-service/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/interaction-service/internal/database"
	"github.com/RyeT7/WEB-RU-242/interaction-service/internal/infrastructure/repository"
	"google.golang.org/grpc"
)

func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatal(err)
	}
	interactionRepository := repository.NewInteractionRepository(db)

	grpcPort := os.Getenv("GRPC_PORT")

	grpcServer := grpc.NewServer()

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatal(err)
	}

	controller.NewInteractionGRPCHandler(grpcServer, *interactionRepository)

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
