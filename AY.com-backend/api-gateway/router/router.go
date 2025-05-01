package router

import (
	"github.com/RyeT7/WEB-RU-242/handler"
	"github.com/gin-gonic/gin"
)

func InitRouter(r *gin.Engine, userHandler *handler.UserHandler, authHandler *handler.AuthHandler) {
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
			auth.POST("/google/login", authHandler.GoogleSignIn)
		}
	}
}
