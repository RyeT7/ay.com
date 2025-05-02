package handler

import (
	"context"
	"net/http"

	"github.com/RyeT7/WEB-RU-242/clients"
	"github.com/RyeT7/WEB-RU-242/entities"
	"github.com/RyeT7/WEB-RU-242/pb/user"
	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserHandler struct {
	client *clients.UserServiceClient
}

func NewUserHandler(client *clients.UserServiceClient) UserHandler {
	return UserHandler{
		client: client,
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req entities.CreateUserRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.CreateUserRequest{
		Name:                      req.Name,
		Username:                  req.Username,
		Email:                     req.Email,
		Password:                  req.Password,
		Gender:                    req.Gender,
		ProfilePicture:            req.ProfilePicture,
		ProfilePictureContentType: req.ProfilePictureContentType,
		Banner:                    req.Banner,
		BannerContentType:         req.BannerContentType,
		Dob:                       timestamppb.New(*req.Dob),
	}

	resp, err := h.client.CreateUser(context.Background(), reqP)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *UserHandler) GetUser(c *gin.Context) {
	var req entities.GetUserRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.GetUserRequest{
		UserID: req.UserID.String(),
	}

	resp, err := h.client.GetUser(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *UserHandler) CheckEmail(c *gin.Context) {
	var req entities.CheckEmailRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.CheckEmailRequest{
		Email: req.Email,
	}

	resp, err := h.client.CheckEmail(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *UserHandler) CheckUsername(c *gin.Context) {
	var req entities.CheckUsernameRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.CheckUsernameRequest{
		Username: req.Username,
	}

	resp, err := h.client.CheckUsername(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *UserHandler) GetSecurityQuestions(c *gin.Context) {

	req := &user.Empty{}

	resp, err := h.client.GetSecurityQuestions(context.Background(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}
