package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/RyeT7/WEB-RU-242/clients"
	"github.com/RyeT7/WEB-RU-242/entities"
	"github.com/RyeT7/WEB-RU-242/pb/auth"
	"github.com/RyeT7/WEB-RU-242/pb/user"
	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserHandler struct {
	client     *clients.UserServiceClient
	authClient *clients.AuthServiceClient
}

func NewUserHandler(client *clients.UserServiceClient, authClient *clients.AuthServiceClient) UserHandler {
	return UserHandler{
		client:     client,
		authClient: authClient,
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
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
		return
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		log.Print(authHeader)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
		return
	}

	reqAcc := &auth.AccessTokenToUserIdRequest{
		AccessToken: parts[1],
	}

	respAcc, err := h.authClient.AccessTokenToUserId(context.Background(), reqAcc)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user id not retrieved"})
		return
	}

	reqP := &user.GetUserRequest{
		UserID: respAcc.UserId,
	}

	resp, err := h.client.GetUser(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"name":           resp.User.Name,
		"username":       resp.User.Username,
		"email":          resp.User.Email,
		"gender":         resp.User.Gender,
		"profilePicture": resp.User.ProfilePicture,
		"banner":         resp.User.Banner,
		"dob":            resp.User.Dob,
	})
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

func (h *UserHandler) UpdateGoogleUser(c *gin.Context) {
	var req entities.UpdateGoogleUserRequest

	err := c.ShouldBindBodyWithJSON(&req)
	if err != nil {
		log.Print(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	dob, err := time.Parse("2006-1-2", req.Dob)
	if err != nil {
		log.Print(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format"})
		return
	}

	reqp := &user.UpdateUserGoogleRequest{
		UserID:                    req.UserID.String(),
		Username:                  req.Username,
		Gender:                    req.Gender,
		ProfilePicture:            req.ProfilePicture,
		ProfilePictureContentType: req.ProfilePictureContentType,
		Banner:                    req.Banner,
		BannerContentType:         req.BannerContentType,
		Dob:                       timestamppb.New(dob),
		SecurityQuestion:          req.SecurityQuestion,
		SecurityAnswer:            req.SecurityAnswer,
	}

	resp, err := h.client.UpdateGoogleUser(context.Background(), reqp)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service failure"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *UserHandler) GetUserProfile(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
		return
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		log.Print(authHeader)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
		return
	}

	reqAcc := &auth.AccessTokenToUserIdRequest{
		AccessToken: parts[1],
	}

	respAcc, err := h.authClient.AccessTokenToUserId(context.Background(), reqAcc)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user id not retrieved"})
		return
	}

	reqP := &user.GetUserProfileRequest{
		Username:   c.Param("username"),
		CurrUserId: respAcc.UserId,
	}

	resp, err := h.client.GetUserProfile(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": resp.Status,
		"data":   resp,
	})
}

func (h *UserHandler) GetAllUserProfiles(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	req := &user.GetAllUserProfilesRequest{
		UserId: userId.(string),
	}

	resp, err := h.client.GetAllUserProfiles(context.Background(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}

func (h *UserHandler) FollowUser(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
		return
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		log.Print(authHeader)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized request"})
		return
	}

	reqAcc := &auth.AccessTokenToUserIdRequest{
		AccessToken: parts[1],
	}

	respAcc, err := h.authClient.AccessTokenToUserId(context.Background(), reqAcc)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user id not retrieved"})
		return
	}

	var req entities.FollowUserRequest

	err = c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.UserFollowUserRequest{
		UserID:            respAcc.UserId,
		FollowingUsername: req.FollowingUsername,
	}

	resp, err := h.client.FollowUser(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}
