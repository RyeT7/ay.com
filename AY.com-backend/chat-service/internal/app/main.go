package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/RyeT7/WEB-RU-242/chat-service/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/chat-service/internal/database"
	"github.com/RyeT7/WEB-RU-242/chat-service/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/chat-service/internal/infrastructure/repository"
	"google.golang.org/grpc"
)

func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatal(err)
	}
	chatRepository := repository.NewChatRepository(db)

	mediaClient, err := services.NewMediaServiceClient()
	if err != nil {
		log.Panic(err)
	}

	grpcPort := os.Getenv("GRPC_PORT")

	grpcServer := grpc.NewServer()

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatal(err)
	}

	controller.NewChatGRPCHandler(grpcServer, *chatRepository, *mediaClient)

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
