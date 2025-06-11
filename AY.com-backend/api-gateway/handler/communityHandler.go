package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/RyeT7/WEB-RU-242/clients"
	"github.com/RyeT7/WEB-RU-242/entities"
	"github.com/RyeT7/WEB-RU-242/pb/community"
	"github.com/gin-gonic/gin"
)

type CommunityHandler struct {
	client     *clients.CommunityServiceClient
	userClient *clients.UserServiceClient
}

func NewCommunityHandler(client *clients.CommunityServiceClient, userClient *clients.UserServiceClient) CommunityHandler {
	return CommunityHandler{
		client:     client,
		userClient: userClient,
	}
}

func (h *CommunityHandler) CreateCommunity(c *gin.Context) {
	userId, exists := c.Get(entities.CTX_USER_KEY)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user id was not found"})
		return
	}

	var req entities.CreateCommunityRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "bad request"})
		return
	}

	reqP := &community.CreateCommunityRequest{
		CommunityName: req.CommunityName,
		Description:   req.Description,
		Icon:          req.Icon,
		IconType:      req.IconType,
		Category:      req.Category,
		Banner:        req.Banner,
		BannerType:    req.BannerType,
		Rules:         req.Rules,
		UserId:        userId.(string),
	}

	resp, err := h.client.CreateCommunity(context.Background(), reqP)
	if err != nil {
		log.Panic(err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("community service failure: %v", err)})
		return
	}

	
}
