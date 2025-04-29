package main

import (
	"fmt"
	"log"
	"net"
	"strconv"

	"github.com/RyeT7/WEB-RU-242/email-service/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/email-service/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/email-service/internal/infrastructure/config"
	"google.golang.org/grpc"
)

func main() {
	port, err := config.Getenv("SMTP_PORT")
	if err != nil {
		log.Fatal(err)
	}

	smtpPort, err := strconv.Atoi(port)
	if err != nil {
		log.Fatal(err)
	}

	smtpHost, err := config.Getenv("SMTP_HOST")
	if err != nil {
		log.Fatal(err)
	}

	smtpPassword, err := config.Getenv("SMTP_PASSWORD")
	if err != nil {
		log.Fatal(err)
	}

	email, err := config.Getenv("SENDER_EMAIL")
	if err != nil {
		log.Fatal(err)
	}

	name, err := config.Getenv("SENDER_NAME")
	if err != nil {
		log.Fatal(err)
	}

	emailService := services.NewEmailService(smtpHost, smtpPort, smtpPassword, email, name)

	grpcPort, err := config.Getenv("GRPC_PORT")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatal(err)
	}

	controller.NewEmailGRPCHandler(grpcServer, *emailService)

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
