package controller

import (
	"net/http"

	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserHTTPHandler struct {
	userRepository repository.UserRepository
}

func NewUserHTTPHandler(userRepository repository.UserRepository) UserHTTPHandler {
	userHTTPHandler := UserHTTPHandler{
		userRepository: userRepository,
	}

	return userHTTPHandler
}

func (h *UserHTTPHandler) GetUserById(c *gin.Context) {
	var input struct {
		UserID uuid.UUID `json:"userid"`
	}

	err := c.ShouldBindBodyWithJSON(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Input"})
		return
	}

	user, err := h.userRepository.GetUserById(input.UserID)

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database connection failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": user,
	})
}
