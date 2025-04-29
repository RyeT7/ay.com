package main

import (
	"fmt"
	"log"
	"net"

	"github.com/RyeT7/WEB-RU-242/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/internal/database"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/internal/util"
	"google.golang.org/grpc"
)

func main() {
	// Redis
	red, err := controller.NewUserRedisController()
	if err != nil {
		log.Fatal(err)
	}

	// Database
	db, err := database.InitDB()
	if err != nil {
		log.Fatal(err)
	}
	log.Print("DB successfully connected")
	userRepository := repository.NewUserRepository(db, red.Client)

	// GRPC
	grpcPort, err := util.Getenv("GRPC_PORT")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatal(err)
	}

	controller.NewUserGRPCHandler(grpcServer, *userRepository)

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
