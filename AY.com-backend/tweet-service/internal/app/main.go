package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/database"
	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/infrastructure/repository"
	"google.golang.org/grpc"
)

func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatal(err)
	}
	tweetRepository := repository.NewTweetRepository(db)

	mediaClient, err := services.NewMediaServiceClient()
	if err != nil {
		log.Panic(err)
	}

	userClient, err := services.NewUserServiceClient()
	if err != nil {
		log.Panic(err)
	}

	interactionClient, err := services.NewInteractionServiceClient()
	if err != nil {
		log.Panic(err)
	}

	grpcPort := os.Getenv("GRPC_PORT")

	grpcServer := grpc.NewServer()

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatal(err)
	}

	controller.NewTweetGRPCHandler(grpcServer, *tweetRepository, *userClient, *mediaClient, *interactionClient)

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
