package main

import (
	"fmt"
	"log"
	"net"

	"github.com/RyeT7/WEB-RU-242/media-service/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/media-service/internal/database"
	"github.com/RyeT7/WEB-RU-242/media-service/internal/infrastructure/config"
	"github.com/RyeT7/WEB-RU-242/media-service/internal/infrastructure/logger"
	"github.com/RyeT7/WEB-RU-242/media-service/internal/infrastructure/repository"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	err := logger.InitLogger()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	logger.Info("Starting media service")

	supabaseUrl, err := config.Getenv("SUPABASE_URL")
	if err != nil {
		logger.Fatal("Failed to get SUPABASE_URL from environment", zap.Error(err))
	}

	supabaseKey, err := config.Getenv("SUPABASE_KEY")
	if err != nil {
		logger.Fatal("Failed to get SUPABASE_KEY from environment", zap.Error(err))
	}

	bucket, err := config.Getenv("BUCKET")
	if err != nil {
		logger.Fatal("Failed to get BUCKET from environment", zap.Error(err))
	}

	logger.Debug("Initializing storage client",
		zap.String("supabase_url", supabaseUrl),
		zap.String("bucket", bucket))

	client, err := database.InitStorage(supabaseUrl, supabaseKey, bucket)
	if err != nil {
		logger.Fatal("Failed to initialize storage", zap.Error(err))
	}

	logger.Info("Storage client initialized successfully")

	repository := repository.NewMediaRepository(client, bucket)

	grpcPort, err := config.Getenv("GRPC_PORT")
	if err != nil {
		logger.Fatal("Failed to get GRPC_PORT from environment", zap.Error(err))
	}

	grpcServer := grpc.NewServer()
	if err != nil {
		logger.Fatal("Failed to create gRPC server", zap.Error(err))
	}

	controller.NewMediaGRPCHandler(grpcServer, repository)

	logger.Info("gRPC handlers registered")

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		logger.Fatal("Failed to listen on port", zap.String("port", grpcPort), zap.Error(err))
	}

	logger.Info("Media service started successfully", zap.String("port", grpcPort))

	err = grpcServer.Serve(listener)
	if err != nil {
		logger.Fatal("Failed to serve gRPC", zap.Error(err))
	}
}
