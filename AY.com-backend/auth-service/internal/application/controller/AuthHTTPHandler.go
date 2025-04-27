package controller

import (
	"context"
	"net/http"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	userpb "github.com/RyeT7/WEB-RU-242/pb"
	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthHTTPHandler struct {
	gRPCHandler AuthGRPCHandler
}

func NewAuthHTTPHandler(gRPCHandler AuthGRPCHandler) AuthHTTPHandler {
	return AuthHTTPHandler{
		gRPCHandler: gRPCHandler,
	}
}

func (h *AuthHTTPHandler) RegisterUser(c *gin.Context) {
	var req entities.RegisterRequest

	err := c.ShouldBindBodyWithJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	createUserReq := userpb.CreateUserRequest{
		Name:           req.Name,
		Username:       req.Username,
		Email:          req.Email,
		Password:       req.Password,
		Gender:         req.Gender,
		ProfilePicture: req.ProfilePicture,
		Banner:         req.Banner,
		Dob:            timestamppb.New(req.Dob),
	}

	resp, err := h.gRPCHandler.RegisterUser(context.Background(), &createUserReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User service connection failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}
