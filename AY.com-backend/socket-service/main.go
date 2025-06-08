package main

import (
	"fmt"
	"log"
	"os"

	"github.com/RyeT7/WEB-RU-242/socket/handler"
	"github.com/RyeT7/WEB-RU-242/socket/route"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	hubHandler := handler.NewHub()

	go hubHandler.RunHub()

	websocketHandler := handler.NewWebSocketHandler(hubHandler)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	route := route.NewRouter(r, websocketHandler)

	route.InitRouter()

	port := os.Getenv("HTTP_PORT")

	err := r.Run(fmt.Sprintf(":%s", port))

	if err != nil {
		log.Fatal(err)
	}
}
