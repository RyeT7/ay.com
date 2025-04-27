package main

import (
	"fmt"
	"log"

	"github.com/RyeT7/WEB-RU-242/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/internal/application/routes"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	"github.com/gin-gonic/gin"
)

func main() {
	client, err := config.NewUserServiceClient()
	if err != nil {
		log.Fatal(err)
	}
	authGRPCHandler := controller.NewAuthGRPCHandler(client)

	httpPort, err := config.Getenv("HTTP_PORT")
	if err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	routes.InitHTTPRoute(r, *authGRPCHandler)
	err = r.Run(fmt.Sprintf(":%s", httpPort))
	if err != nil {
		log.Fatal(err)
	}
}
