package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/RyeT7/WEB-RU-242/clients"
	"github.com/RyeT7/WEB-RU-242/entities"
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
		authClient: authClient}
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
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	reqP := &user.GetUserRequest{
		UserID: userId.(string),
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
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	reqP := &user.GetUserProfileRequest{
		Username:   c.Param("username"),
		CurrUserId: userId.(string),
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

	var req entities.GetAllUserProfilesRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &user.GetAllUserProfilesRequest{
		BySearch:                 req.BySearch,
		Query:                    req.Query,
		ByProvidedIds:            req.ByProvidedIds,
		UserIds:                  []string{},
		HasLimit:                 req.HasLimit,
		Limit:                    int64(req.Limit),
		OrderDescBy:              req.OrderDescBy,
		OrderAscBy:               req.OrderAscBy,
		IncludeUser:              req.IncludeUser,
		UserId:                   userId.(string),
		ByPage:                   req.ByPage,
		Page:                     int64(req.Page),
		IncludeNotAllowedUserIds: req.IncludeNotAllowedUserIds,
	}

	resp, err := h.client.GetAllUserProfiles(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("user service failure: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": resp,
	})
}

func (h *UserHandler) FollowUser(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.FollowUserRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.UserFollowUserRequest{
		UserID:            userId.(string),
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

func (h *UserHandler) CreatePremiumRequest(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.CreatePremiumRequestRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.CreatePremiumRequestRequest{
		UserID:             userId.(string),
		IdentityCardNumber: req.IdentityCardNumber,
		VerificationReason: req.VerificationReason,
		FacePhoto:          req.FacePhoto,
		FacePhotoType:      req.FacePhotoType,
	}

	resp, err := h.client.CreatePremiumRequest(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  resp.Status,
		"message": resp.Message,
	})
}

func (h *UserHandler) GetUserPremiumStatus(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	reqP := &user.GetUserPremiumStatusRequest{
		UserID: userId.(string),
	}

	resp, err := h.client.GetUserPremiumStatus(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":              resp.Status,
		"isPremium":           resp.IsPremium,
		"pendingVerification": resp.PendingVerification,
	})
}

func (h *UserHandler) GetAllPendingPremiumRequests(c *gin.Context) {
	reqP := &user.Empty{}

	resp, err := h.client.GetAllPendingPremiumRequests(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}
	var requests []entities.PremiumRequestItem
	for _, req := range resp.Requests {
		requests = append(requests, entities.PremiumRequestItem{
			RequestId:              req.RequestId,
			UserID:                 req.UserID,
			UserName:               req.UserName,
			UserUsername:           req.UserUsername,
			UserProfilePicture:     req.UserProfilePicture,
			EncryptedNICN:          req.EncryptedNICN,
			DecryptedNICN:          req.DecryptedNICN,
			Reason:                 req.Reason,
			FaceVerificationPicURL: req.FaceVerificationPicURL,
			Status:                 req.Status,
			CreatedAt:              req.CreatedAt.AsTime().Format(time.RFC3339),
			UpdatedAt:              req.UpdatedAt.AsTime().Format(time.RFC3339),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   resp.Status,
		"requests": requests,
	})
}

func (h *UserHandler) ApprovePremiumRequest(c *gin.Context) {
	var req entities.ApprovePremiumRequestRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.ApprovePremiumRequestRequest{
		RequestId: req.RequestId,
	}

	resp, err := h.client.ApprovePremiumRequest(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  resp.Status,
		"message": resp.Message,
	})
}

func (h *UserHandler) RejectPremiumRequest(c *gin.Context) {
	var req entities.RejectPremiumRequestRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.RejectPremiumRequestRequest{
		RequestId: req.RequestId,
	}

	resp, err := h.client.RejectPremiumRequest(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  resp.Status,
		"message": resp.Message,
	})
}

func (h *UserHandler) GetSecurityQuestionByEmail(c *gin.Context) {
	var req entities.GetSecurityQuestionRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.GetUserSecurityQuestionByEmailRequest{
		Email: req.Email,
	}

	resp, err := h.client.GetUserSecurityQuestionByEmail(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":           resp.Status,
		"securityQuestion": resp.SecurityQuestion,
		"securityAnswer":   resp.SecurityAnswer,
	})
}

func (h *UserHandler) UpdatePasswordByEmail(c *gin.Context) {
	var req entities.UpdatePasswordByEmailRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request invalid"})
		return
	}

	reqP := &user.UpdateUserPasswordByEmailRequest{
		Email:       req.Email,
		NewPassword: req.NewPassword,
	}

	resp, err := h.client.UpdateUserPasswordByEmail(context.Background(), reqP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user service error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": resp.Status,
	})
}
