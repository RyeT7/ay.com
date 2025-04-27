package routes

import (
	"github.com/RyeT7/WEB-RU-242/internal/application/controller"
	"github.com/gin-gonic/gin"
)

func InitHTTPRoute(r *gin.Engine, gRPCHandler controller.AuthGRPCHandler) {
	hTTPHandler := controller.NewAuthHTTPHandler(gRPCHandler)
	r.POST("/register", hTTPHandler.RegisterUser)
}
