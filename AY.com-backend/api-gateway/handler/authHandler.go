package handler

import (
	"context"
	"log"
	"net/http"
	"time"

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
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	dob, err := time.Parse("2006-1-2", req.Dob)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format"})
		return
	}

	reqP := &auth.RegisterUserRequest{
		Name:                      req.Name,
		Username:                  req.Username,
		Email:                     req.Email,
		Password:                  req.Password,
		Gender:                    req.Gender,
		ProfilePicture:            req.ProfilePicture,
		ProfilePictureContentType: req.ProfilePictureContentType,
		Banner:                    req.Banner,
		BannerContentType:         req.BannerContentType,
		Dob:                       timestamppb.New(dob),
		SecurityQuestion:          req.SecurityQuestion,
		SecurityAnswer:            req.SecurityAnswer,
		Otp:                       req.Otp,
	}

	resp, err := h.client.RegisterUser(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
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

	if resp.AccessToken == "" || resp.RefreshToken == "" {
		log.Printf("Failure of token generationg for %s", req.Email)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token generated invalid"})
		return
	}

	c.SetCookie("refresh_token", resp.RefreshToken, 14*24*3600, "/", "", true, true)
	c.JSON(http.StatusOK, gin.H{"access_token": resp.AccessToken})
}

func (h *AuthHandler) SendOTP(c *gin.Context) {
	var req entities.SendOTPRequest

	err := c.ShouldBindBodyWithJSON(&req)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &auth.SendOTPRequest{
		Email: req.Email,
	}

	resp, err := h.client.SendOTP(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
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

	if resp.AccessToken != "" && resp.RefreshToken != "" {
		c.SetCookie("refresh_token", resp.RefreshToken, 14*24*3600, "/", "", true, true)
		c.JSON(http.StatusOK, gin.H{"access_token": resp.AccessToken})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	cookie, err := c.Cookie("refresh_token")

	if err != nil || cookie == "" {
		log.Print("token malformed")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "requires a refresh token"})
		c.Abort()
		return
	}

	reqP := &auth.RefreshRequest{
		RefreshToken: cookie,
	}

	resp, err := h.client.Refresh(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "auth service error, can not refresh token"})
		return
	}

	c.SetCookie("refresh_token", resp.RefreshToken, 14*24*3600, "/", "", true, true)
	c.JSON(http.StatusOK, gin.H{"access_token": resp.AccessToken})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	cookie, err := c.Cookie("refresh_token")
	if err != nil || cookie == "" {
		log.Print("token does not exist")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh token is required for this process"})
		c.Abort()
		return
	}

	reqP := &auth.LogoutRequest{
		RefreshToken: cookie,
	}

	resp, err := h.client.Logout(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		return
	}

	c.SetCookie("refresh_token", "", -1, "/", "", true, true)
	c.JSON(http.StatusOK, gin.H{"data": resp})
}

func (h *AuthHandler) AccessTokenToUserId(ctx context.Context, req *auth.AccessTokenToUserIdRequest) (*auth.AccessTokenToUserIdResponse, error) {
	return h.client.AccessTokenToUserId(ctx, req)
}
