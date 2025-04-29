package main

import (
	"fmt"
	"log"

	"github.com/RyeT7/WEB-RU-242/clients"
	"github.com/RyeT7/WEB-RU-242/handler"
	"github.com/RyeT7/WEB-RU-242/util"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	userClient, err := clients.NewUserServiceClient()
	if err != nil {
		log.Fatal(err)
	}
	authClient, err := clients.NewAuthServiceClient()
	if err != nil {
		log.Fatal(err)
	}

	port, err := util.Getenv("HTTP_PORT")
	if err != nil {
		log.Fatal(err)
	}

	userHandler := handler.NewUserHandler(userClient)
	authHandler := handler.NewAuthHandler(authClient)

	r := gin.Default()

	r.Use(cors.Default())

	api := r.Group("api")
	{
		user := api.Group("/user")
		{
			user.GET("/user", userHandler.GetUser)
		}
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.RegisterUser)
			auth.POST("/login", authHandler.LoginUser)
			auth.POST("/send-otp", authHandler.SendOTP)
		}
	}

	err = r.Run(fmt.Sprintf(":%s", port))

	if err != nil {
		log.Fatal(err)
	}
}
