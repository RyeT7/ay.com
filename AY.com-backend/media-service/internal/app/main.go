package main

import (
	"fmt"
	"log"
	"net"

	"github.com/RyeT7/WEB-RU-242/media-service/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/media-service/internal/database"
	"github.com/RyeT7/WEB-RU-242/media-service/internal/infrastructure/config"
	"github.com/RyeT7/WEB-RU-242/media-service/internal/infrastructure/repository"
	"google.golang.org/grpc"
)

func main() {
	supabaseUrl, err := config.Getenv("SUPABASE_URL")
	if err != nil {
		log.Fatal(err)
	}

	supabaseKey, err := config.Getenv("SUPABASE_KEY")
	if err != nil {
		log.Fatal(err)
	}

	bucket, err := config.Getenv("BUCKET")
	if err != nil {
		log.Fatal(err)
	}

	client, err := database.InitStorage(supabaseUrl, supabaseKey, bucket)
	if err != nil {
		log.Fatalf("failed to initialize storage: %v", err)
	}

	repository := repository.NewMediaRepository(client, bucket)

	grpcPort, err := config.Getenv("GRPC_PORT")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	if err != nil {
		log.Fatal(err)
	}

	controller.NewMediaGRPCHandler(grpcServer, repository)

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatal(err)
	}

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
