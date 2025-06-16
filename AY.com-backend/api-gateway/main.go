package main

import (
	"fmt"
	"log"

	"github.com/RyeT7/WEB-RU-242/clients"
	_ "github.com/RyeT7/WEB-RU-242/docs"
	"github.com/RyeT7/WEB-RU-242/handler"
	"github.com/RyeT7/WEB-RU-242/router"
	"github.com/RyeT7/WEB-RU-242/util"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// @title RU Web TPA APIs
// @version 1.0
// @description RU Web TPA
// @host localhost:7900
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	userClient, err := clients.NewUserServiceClient()
	if err != nil {
		log.Fatal(err)
	}
	authClient, err := clients.NewAuthServiceClient()
	if err != nil {
		log.Fatal(err)
	}
	tweetClient, err := clients.NewTweetServiceClient()
	if err != nil {
		log.Fatal(err)
	}
	chatClient, err := clients.NewChatServiceClient()
	if err != nil {
		log.Fatal(err)
	}
	communityClient, err := clients.NewCommunityServiceClient()
	if err != nil {
		log.Fatal(err)
	}

	port, err := util.Getenv("HTTP_PORT")
	if err != nil {
		log.Fatal(err)
	}

	userHandler := handler.NewUserHandler(userClient, authClient)
	authHandler := handler.NewAuthHandler(authClient)
	tweetHandler := handler.NewTweetHandler(tweetClient, authClient)
	chatHandler := handler.NewChatHandler(chatClient, userClient)
	communityHandler := handler.NewCommunityHandler(communityClient, userClient)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	route := router.NewRouter(r, &userHandler, &authHandler, &tweetHandler, &chatHandler, &communityHandler)

	route.InitRouter()

	err = r.Run(fmt.Sprintf(":%s", port))

	if err != nil {
		log.Fatal(err)
	}
}
