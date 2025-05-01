package handler

import (
	"context"
	"log"
	"net/http"

	"github.com/RyeT7/WEB-RU-242/clients"
	"github.com/RyeT7/WEB-RU-242/entities"
	"github.com/RyeT7/WEB-RU-242/pb/auth"
	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthHandler struct {
	client *clients.AuthServiceClient
}

func NewAuthHandler(client *clients.AuthServiceClient) AuthHandler {
	return AuthHandler{
		client: client,
	}
}

func (h *AuthHandler) RegisterUser(c *gin.Context) {
	var req entities.RegisterUserRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &auth.RegisterUserRequest{
		Name:           req.Name,
		Username:       req.Username,
		Email:          req.Email,
		Password:       req.Password,
		Gender:         req.Gender,
		ProfilePicture: req.ProfilePicture,
		Banner:         req.Banner,
		Dob:            timestamppb.New(*req.Dob),
		Otp:            req.Otp,
	}

	resp, err := h.client.RegisterUser(context.Background(), reqP)
	if err != nil {
		log.Print(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "auth service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *AuthHandler) LoginUser(c *gin.Context) {
	var req entities.LoginUserRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &auth.LoginUserRequest{
		Email:    req.Email,
		Password: req.Password,
	}

	resp, err := h.client.LoginUser(context.Background(), reqP)
	if err != nil {
		log.Print(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "auth service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *AuthHandler) SendOTP(c *gin.Context) {
	var req entities.SendOTPRequest

	err := c.ShouldBindBodyWithJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &auth.SendOTPRequest{
		Email: req.Email,
	}

	resp, err := h.client.SendOTP(context.Background(), reqP)
	if err != nil {
		log.Print(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "auth service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *AuthHandler) GoogleSignIn(c *gin.Context) {
	var code entities.GoogleSignInRequest
	err := c.ShouldBindBodyWithJSON(&code)
	if err != nil {
		log.Panic(err)
		log.Print(c.Request.Body)
		c.JSON(http.StatusBadRequest, gin.H{"error": "code unavailable, invalid request"})
		return
	}

	reqP := &auth.GoogleSignInRequest{
		Code: code.Code,
	}

	resp, err := h.client.GoogleSignIn(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "auth service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}
