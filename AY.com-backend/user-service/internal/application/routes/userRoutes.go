package routes

import (
	"github.com/RyeT7/WEB-RU-242/internal/application/controller"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	"github.com/gin-gonic/gin"
)

func InitHTTPRoute(r *gin.Engine, repository repository.UserRepository) {
	userController := controller.NewUserHTTPHandler(repository)
	r.GET("/user", userController.GetUserById)
}
